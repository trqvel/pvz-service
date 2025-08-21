package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	outbox "gitlab.ozon.dev/trqvel/homework/internal/outbox"
)

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	brokers := getenv("KAFKA_BROKERS", "kafka:9092")
	topic := getenv("EVENTS_TOPIC", "pvz.events-log")
	group := getenv("GROUP_ID", "pvz-notifier")

	consumer := outbox.NewReader(brokers, topic, group)
	defer consumer.Close()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	log.Printf("[notifier] listening topic=%s group=%s brokers=%s", topic, group, brokers)

	err := consumer.Run(ctx, func(ctx context.Context, m outbox.Message) error {
		if err := outbox.Validate(m.Value); err != nil {
			return err
		}

		log.Printf("[notifier] event: key=%s value=%s partition=%d offset=%d",
			string(m.Key), string(m.Value), m.Partition, m.Offset)
		return nil
	})

	if err != nil && err != context.Canceled {
		log.Fatalf("[notifier] stopped with error: %v", err)
	}
	log.Println("[notifier] graceful stop")
}
