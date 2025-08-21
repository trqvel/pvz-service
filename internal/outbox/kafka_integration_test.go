package outbox

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
)

func TestKafkaRoundTrip(t *testing.T) {
	brokers := os.Getenv("KAFKA_BROKERS")
	if brokers == "" {
		t.Skip("KAFKA_BROKERS not set")
	}
	const topic = "pvz.events-log"

	w := kafka.Writer{
		Addr:     kafka.TCP(brokers),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
	defer w.Close()

	msg := kafka.Message{Key: []byte("k1"), Value: []byte(`{"event_id":"00000000-0000-0000-0000-000000000000","event_type":"order_accepted","timestamp":"` + time.Now().UTC().Format(time.RFC3339) + `","actor":{"type":"courier","id":"x"},"order":{"id":"o1","user_id":"u1","status":"new"},"source":"pvz-api"}`)}
	if err := w.WriteMessages(context.Background(), msg); err != nil {
		t.Fatalf("write: %v", err)
	}

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{brokers},
		GroupID:        "pvz-int-tests",
		Topic:          topic,
		CommitInterval: 0,
		MaxWait:        500 * time.Millisecond,
	})
	defer r.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	m, err := r.ReadMessage(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(m.Key) != "k1" {
		t.Fatalf("unexpected key: %s", string(m.Key))
	}
	_ = r.CommitMessages(ctx, m)
}
