package outbox

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

type Message = kafka.Message

type Handler func(ctx context.Context, m Message) error

type Reader struct{ r *kafka.Reader }

func NewReader(brokers, topic, group string) *Reader {
	return &Reader{r: kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{brokers},
		Topic:          topic,
		GroupID:        group,
		CommitInterval: 0,
		MaxWait:        500 * time.Millisecond,
	})}
}

func (c *Reader) Close() error { return c.r.Close() }

func (c *Reader) Run(ctx context.Context, h Handler) error {
	defer c.r.Close()

	for {
		m, err := c.r.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				return context.Canceled
			}
			return err
		}

		if err := h(ctx, m); err != nil {
			log.Printf("[consumer] handler error (no commit): %v; payload=%s", err, string(m.Value))
			continue
		}

		if err := c.r.CommitMessages(ctx, m); err != nil {
			return err
		}
	}
}
