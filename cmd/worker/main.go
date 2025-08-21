package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	outbox "gitlab.ozon.dev/trqvel/homework/internal/outbox"
	pg "gitlab.ozon.dev/trqvel/homework/internal/storage/postgres"
)

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN env not set")
	}
	brokers := getenv("KAFKA_BROKERS", "kafka:9092")
	topic := getenv("EVENTS_TOPIC", "pvz.events-log")

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer db.Close()

	repo := pg.NewOutboxRepo(db)
	writer := outbox.NewWriter(brokers, topic, 50*time.Millisecond, 128*1024)
	defer writer.Close()

	cfg := outbox.Config{
		PollLimit:        50,
		IdleTick:         300 * time.Millisecond,
		RetryBaseBackoff: 500 * time.Millisecond,
		RetryMaxBackoff:  5 * time.Second,
		BatchTimeout:     50 * time.Millisecond,
		BatchBytes:       128 * 1024,

		AttemptCooldown: 2 * time.Second,
		MaxAttempts:     3,
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	log.Printf("[worker] start brokers=%s topic=%s", brokers, topic)
	if err := outbox.Run(ctx, repo, writer, cfg, outbox.Validate); err != nil && err != context.Canceled {
		log.Fatalf("[worker] stopped with error: %v", err)
	}
	log.Println("[worker] graceful stop")
}
