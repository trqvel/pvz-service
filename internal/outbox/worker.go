package outbox

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

type Producer interface {
	Write(ctx context.Context, msgs ...kafka.Message) error
	Close() error
}

type Repo interface {
	LockCreated(ctx context.Context, limit int) (ids []uuid.UUID, payloads [][]byte, _ error)
	LockProcessingDue(ctx context.Context, limit int, cooldown time.Duration, maxAttempts int) (ids []uuid.UUID, payloads [][]byte, _ error)
	MarkCompleted(ctx context.Context, ids []uuid.UUID) error
	MarkAttemptFailed(ctx context.Context, ids []uuid.UUID, cause error, maxAttempts int) error
}

type Config struct {
	PollLimit        int
	IdleTick         time.Duration
	RetryBaseBackoff time.Duration
	RetryMaxBackoff  time.Duration
	BatchTimeout     time.Duration
	BatchBytes       int64

	AttemptCooldown time.Duration
	MaxAttempts     int
}

type ValidateFunc func(jsonPayload []byte) error

func Run(ctx context.Context, repo Repo, prod Producer, cfg Config, validate ValidateFunc) error {
	backoff := cfg.RetryBaseBackoff
	if cfg.PollLimit <= 0 {
		cfg.PollLimit = 50
	}
	if cfg.IdleTick <= 0 {
		cfg.IdleTick = 300 * time.Millisecond
	}
	if cfg.RetryBaseBackoff <= 0 {
		cfg.RetryBaseBackoff = 500 * time.Millisecond
	}
	if cfg.RetryMaxBackoff <= 0 {
		cfg.RetryMaxBackoff = 5 * time.Second
	}
	if cfg.AttemptCooldown <= 0 {
		cfg.AttemptCooldown = 2 * time.Second
	}
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 3
	}

	for {
		select {
		case <-ctx.Done():
			return context.Canceled
		default:
		}

		if _, _, err := repo.LockCreated(ctx, cfg.PollLimit); err != nil {
			backoff = sleepBackoff(ctx, backoff, cfg.RetryMaxBackoff)
			continue
		}

		ids, payloads, err := repo.LockProcessingDue(ctx, cfg.PollLimit, cfg.AttemptCooldown, cfg.MaxAttempts)
		if err != nil {
			backoff = sleepBackoff(ctx, backoff, cfg.RetryMaxBackoff)
			continue
		}

		if len(ids) == 0 {
			select {
			case <-ctx.Done():
				return context.Canceled
			case <-time.After(cfg.IdleTick):
			}
			backoff = cfg.RetryBaseBackoff
			continue
		}

		msgs := make([]kafka.Message, 0, len(ids))
		var sendIDs []uuid.UUID
		for i, id := range ids {
			p := payloads[i]
			if validate != nil {
				if err := validate(p); err != nil {
					_ = repo.MarkAttemptFailed(ctx, []uuid.UUID{id}, fmt.Errorf("VALIDATION_FAILED: %w", err), cfg.MaxAttempts)
					continue
				}
			}
			msgs = append(msgs, kafka.Message{
				Key:   []byte(id.String()),
				Value: p,
				Time:  time.Now(),
			})
			sendIDs = append(sendIDs, id)
		}

		if len(sendIDs) == 0 {
			backoff = cfg.RetryBaseBackoff
			continue
		}

		if err := prod.Write(ctx, msgs...); err != nil {
			_ = repo.MarkAttemptFailed(ctx, sendIDs, err, cfg.MaxAttempts)
			backoff = sleepBackoff(ctx, backoff, cfg.RetryMaxBackoff)
			continue
		}

		if err := repo.MarkCompleted(ctx, sendIDs); err != nil {
			backoff = sleepBackoff(ctx, backoff, cfg.RetryMaxBackoff)
			continue
		}

		backoff = cfg.RetryBaseBackoff
	}
}

func sleepBackoff(ctx context.Context, current, max time.Duration) time.Duration {
	if current <= 0 {
		current = 100 * time.Millisecond
	}
	next := current * 2
	if next > max {
		next = max
	}

	jitter := time.Duration(rand.Int63n(int64(next / 5)))
	delay := next - jitter

	select {
	case <-ctx.Done():
	case <-time.After(delay):
	}
	return next
}
