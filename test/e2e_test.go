package test

import (
	"context"
	"net"
	"os"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"

	gen "gitlab.ozon.dev/trqvel/homework/api/gen"
	file "gitlab.ozon.dev/trqvel/homework/internal/storage/file"
	apipkg "gitlab.ozon.dev/trqvel/homework/internal/transport"
	grpcsvc "gitlab.ozon.dev/trqvel/homework/internal/transport/grpc"
	"gitlab.ozon.dev/trqvel/homework/internal/workerpool"
)

func startTestServer(t *testing.T) (gen.OrdersServiceClient, func()) {
	t.Helper()

	tmp, err := os.CreateTemp(t.TempDir(), "orders-*.json")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	_ = tmp.Close()

	store, err := file.New(tmp.Name())
	if err != nil {
		t.Fatalf("new repo: %v", err)
	}

	pool := workerpool.New(4)

	adapter := apipkg.NewStorageAdapter(store, pool)
	service := grpcsvc.NewService(adapter)

	grpcServer := grpc.NewServer()
	gen.RegisterOrdersServiceServer(grpcServer, service)

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	go func() {
		_ = grpcServer.Serve(lis)
	}()

	conn, err := grpc.Dial(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}

	client := gen.NewOrdersServiceClient(conn)
	cleanup := func() {
		conn.Close()
		grpcServer.GracefulStop()
		pool.Stop()
	}
	return client, cleanup
}

func TestE2E_AcceptAndList(t *testing.T) {
	client, cleanup := startTestServer(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	exp := time.Now().Add(1 * time.Hour)
	acceptReq := &gen.AcceptOrderRequest{
		OrderId:   1,
		UserId:    10,
		ExpiresAt: timestamppb.New(exp),
		Weight:    2.5,
		Price:     100,
	}

	if _, err := client.AcceptOrder(ctx, acceptReq); err != nil {
		t.Fatalf("accept order: %v", err)
	}

	listReq := &gen.ListOrdersRequest{UserId: 10}
	listResp, err := client.ListOrders(ctx, listReq)
	if err != nil {
		t.Fatalf("list orders: %v", err)
	}
	if len(listResp.Orders) != 1 {
		t.Fatalf("expected 1 order, got %d", len(listResp.Orders))
	}
	got := listResp.Orders[0]
	if got.OrderId != 1 {
		t.Fatalf("unexpected order id: %d", got.OrderId)
	}
	if got.Status != gen.OrderStatus_ORDER_STATUS_EXPECTS {
		t.Fatalf("unexpected status: %v", got.Status)
	}
}

func TestE2E_AcceptAndIssue(t *testing.T) {
	client, cleanup := startTestServer(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	exp := time.Now().Add(1 * time.Hour)
	acceptReq := &gen.AcceptOrderRequest{
		OrderId:   2,
		UserId:    20,
		ExpiresAt: timestamppb.New(exp),
		Weight:    3,
		Price:     200,
	}
	if _, err := client.AcceptOrder(ctx, acceptReq); err != nil {
		t.Fatalf("accept order: %v", err)
	}

	procReq := &gen.ProcessOrdersRequest{
		UserId:   20,
		Action:   gen.ActionType_ACTION_TYPE_ISSUE,
		OrderIds: []uint64{2},
	}
	procResp, err := client.ProcessOrders(ctx, procReq)
	if err != nil {
		t.Fatalf("process orders: %v", err)
	}
	if len(procResp.Processed) != 1 || procResp.Processed[0] != 2 {
		t.Fatalf("expected processed order 2, got %v", procResp.Processed)
	}
	if len(procResp.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", procResp.Errors)
	}

	listResp, err := client.ListOrders(ctx, &gen.ListOrdersRequest{UserId: 20})
	if err != nil {
		t.Fatalf("list orders: %v", err)
	}
	if len(listResp.Orders) != 1 || listResp.Orders[0].Status != gen.OrderStatus_ORDER_STATUS_ACCEPTED {
		t.Fatalf("unexpected list after issue: %v", listResp.Orders)
	}
}
