package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	gen "gitlab.ozon.dev/trqvel/homework/api/gen"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/repository"
	"gitlab.ozon.dev/trqvel/homework/internal/metrics"
	cachedrepo "gitlab.ozon.dev/trqvel/homework/internal/storage/cachedrepo"
	file "gitlab.ozon.dev/trqvel/homework/internal/storage/file"
	"gitlab.ozon.dev/trqvel/homework/internal/storage/postgres"
	"gitlab.ozon.dev/trqvel/homework/internal/tracing"
	"gitlab.ozon.dev/trqvel/homework/internal/transport"
	grpcsvc "gitlab.ozon.dev/trqvel/homework/internal/transport/grpc"
	"gitlab.ozon.dev/trqvel/homework/internal/transport/grpc/middleware"
	api "gitlab.ozon.dev/trqvel/homework/internal/transport/http"
	"gitlab.ozon.dev/trqvel/homework/internal/workerpool"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	otelgrpc "go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

const (
	defaultGRPCPort    = "8080"
	defaultHTTPPort    = "8081"
	defaultSwaggerPort = "8082"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func durenv(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func intenv(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func main() {
	grpcPort := defaultGRPCPort
	httpPort := defaultHTTPPort
	swaggerPort := defaultSwaggerPort

	store, err := func() (repository.OrderRepository, error) {
		dsn := os.Getenv("DB_DSN")
		if dsn == "" {
			return file.New("orders.json")
		}
		cli, err := postgres.New(postgres.Config{WriteDSN: dsn})
		if err != nil {
			return nil, err
		}
		return postgres.NewPostgres(cli), nil
	}()
	if err != nil {
		log.Fatal(err)
	}

	cacheCfg := cachedrepo.Config{
		Policy:       getenv("CACHE_POLICY", "lru"),
		Capacity:     intenv("CACHE_CAPACITY", 10000),
		TTLByID:      durenv("CACHE_TTL_BY_ID", 30*time.Second),
		TTLByUser:    durenv("CACHE_TTL_BY_USER", 30*time.Second),
		TTLReturns:   durenv("CACHE_TTL_RETURNS", 15*time.Second),
		TTLHistory:   durenv("CACHE_TTL_HISTORY", 10*time.Second),
		CleanupEvery: durenv("CACHE_CLEANUP_INTERVAL", time.Second),
	}
	store = cachedrepo.New(store, cacheCfg)

	pool := workerpool.New(workerpool.DefaultSize())
	defer pool.Stop()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	shutdown, err := tracing.Init(ctx)
	if err != nil {
		log.Fatalf("otel init: %v", err)
	}
	defer func() { _ = shutdown(context.Background()) }()

	rateLimiter := middleware.NewRateLimiter(5)
	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(
			rateLimiter.UnaryServerInterceptor(),
		),
	)

	storageAdapter := transport.NewStorageAdapter(store, pool)
	ordersService := grpcsvc.NewService(storageAdapter)
	gen.RegisterOrdersServiceServer(grpcServer, ordersService)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	go func() {
		log.Printf("gRPC listening on :%s", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("gRPC serve error: %v", err)
		}
	}()

	mux := runtime.NewServeMux()
	dialOpts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := gen.RegisterOrdersServiceHandlerFromEndpoint(ctx, mux, "localhost:"+grpcPort, dialOpts); err != nil {
		log.Fatalf("gateway register error: %v", err)
	}

	resizeHandler := func(w http.ResponseWriter, r *http.Request) {
		sizeStr := r.URL.Query().Get("size")
		n, err := strconv.Atoi(sizeStr)
		if err != nil || n <= 0 {
			http.Error(w, "invalid size", http.StatusBadRequest)
			return
		}
		pool.Resize(n)
		w.WriteHeader(http.StatusNoContent)
	}

	metrics.MustRegister()

	rootMux := http.NewServeMux()
	rootMux.HandleFunc("/admin/resize", resizeHandler)
	rootMux.Handle("/metrics", metrics.Handler())
	rootMux.Handle("/", api.EnableCORS(mux))

	httpSrv := &http.Server{
		Addr:    ":" + httpPort,
		Handler: tracing.HTTPHandler(rootMux, "http-gateway"),
	}

	go func() {
		log.Printf("HTTP gateway listening on :%s", httpPort)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP serve error: %v", err)
		}
	}()

	swaggerSrv := &http.Server{
		Addr:    ":" + swaggerPort,
		Handler: api.SwaggerHandler(),
	}

	go func() {
		log.Printf("Swagger UI listening on :%s", swaggerPort)
		if err := swaggerSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Swagger serve error: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	shutdownCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutCancel()

	log.Println("Shutting down HTTP gateway...")
	_ = httpSrv.Shutdown(shutdownCtx)

	log.Println("Shutting down Swagger UI...")
	_ = swaggerSrv.Shutdown(shutdownCtx)

	log.Println("Stopping gRPC server...")
	grpcServer.GracefulStop()

	log.Println("All servers stopped")
}
