package outbox

import (
	"context"
	"time"

	"github.com/segmentio/kafka-go"
)

type Writer struct{ w *kafka.Writer }

func NewWriter(brokers, topic string, batchTimeout time.Duration, batchBytes int64) *Writer {
	return &Writer{w: &kafka.Writer{
		Addr:                   kafka.TCP(brokers),
		Topic:                  topic,
		Balancer:               &kafka.LeastBytes{},
		RequiredAcks:           kafka.RequireAll,
		BatchTimeout:           batchTimeout,
		BatchBytes:             batchBytes,
		AllowAutoTopicCreation: false,
	}}
}

func (w *Writer) Write(ctx context.Context, msgs ...kafka.Message) error {
	return w.w.WriteMessages(ctx, msgs...)
}

func (w *Writer) Close() error { return w.w.Close() }
