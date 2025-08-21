package outbox

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

type fakeRepo struct {
	mu    sync.Mutex
	recs  map[uuid.UUID]*rec
	order []uuid.UUID
}

type rec struct {
	status         string
	payload        []byte
	attempts       int
	lastAttempt    time.Time
	completed, fin bool
	err            string
}

func newFakeRepo() *fakeRepo { return &fakeRepo{recs: map[uuid.UUID]*rec{}} }

func (r *fakeRepo) addCreated(p []byte) uuid.UUID {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := uuid.New()
	r.recs[id] = &rec{status: "CREATED", payload: p}
	r.order = append(r.order, id)
	return id
}

func (r *fakeRepo) LockCreated(ctx context.Context, limit int) ([]uuid.UUID, [][]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var ids []uuid.UUID
	var payloads [][]byte
	for _, id := range r.order {
		if len(ids) >= limit {
			break
		}
		if r.recs[id].status == "CREATED" {
			r.recs[id].status = "PROCESSING"
			ids = append(ids, id)
			payloads = append(payloads, r.recs[id].payload)
		}
	}
	return ids, payloads, nil
}

func (r *fakeRepo) LockProcessingDue(ctx context.Context, limit int, cooldown time.Duration, maxAttempts int) ([]uuid.UUID, [][]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	var ids []uuid.UUID
	var payloads [][]byte
	for _, id := range r.order {
		if len(ids) >= limit {
			break
		}
		rec := r.recs[id]
		if rec.status == "PROCESSING" && rec.attempts < maxAttempts &&
			(rec.lastAttempt.IsZero() || rec.lastAttempt.Add(cooldown).Before(now)) {
			rec.lastAttempt = now
			ids = append(ids, id)
			payloads = append(payloads, rec.payload)
		}
	}
	return ids, payloads, nil
}

func (r *fakeRepo) MarkCompleted(ctx context.Context, ids []uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, id := range ids {
		r.recs[id].status = "COMPLETED"
		r.recs[id].completed = true
	}
	return nil
}

func (r *fakeRepo) MarkAttemptFailed(ctx context.Context, ids []uuid.UUID, cause error, maxAttempts int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, id := range ids {
		rec := r.recs[id]
		rec.attempts++
		rec.lastAttempt = time.Now()
		if rec.attempts >= maxAttempts {
			rec.status = "FAILED"
			rec.err = "NO_ATTEMPTS_LEFT"
		} else {
			rec.err = cause.Error()
		}
	}
	return nil
}

type fakeProducer struct {
	failN int
	mu    sync.Mutex
	sent  int
}

func (p *fakeProducer) Write(ctx context.Context, msgs ...kafka.Message) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.failN > 0 {
		p.failN--
		return errors.New("kafka down")
	}
	p.sent += len(msgs)
	return nil
}
func (p *fakeProducer) Close() error { return nil }

func smallCfg() Config {
	return Config{
		PollLimit:        10,
		IdleTick:         20 * time.Millisecond,
		RetryBaseBackoff: 10 * time.Millisecond,
		RetryMaxBackoff:  50 * time.Millisecond,
		AttemptCooldown:  5 * time.Millisecond,
		MaxAttempts:      3,
	}
}

func TestWorker_Success(t *testing.T) {
	repo := newFakeRepo()
	id := repo.addCreated([]byte(`{"event_id":"` + uuid.NewString() + `","event_type":"order_accepted","timestamp":"` + time.Now().UTC().Format(time.RFC3339) + `","actor":{"type":"courier","id":"c1"},"order":{"id":"o1","user_id":"u1","status":"new"},"source":"pvz-api"}`))

	p := &fakeProducer{}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	err := Run(ctx, repo, p, smallCfg(), Validate)
	if err != nil && err != context.Canceled {
		t.Fatalf("run: %v", err)
	}

	repo.mu.Lock()
	defer repo.mu.Unlock()
	if !repo.recs[id].completed {
		t.Fatalf("must be completed")
	}
	if p.sent == 0 {
		t.Fatalf("nothing sent")
	}
}

func TestWorker_RetryAndFail(t *testing.T) {
	repo := newFakeRepo()
	id := repo.addCreated([]byte(`{"event_id":"` + uuid.NewString() + `","event_type":"order_issued","timestamp":"` + time.Now().UTC().Format(time.RFC3339) + `","actor":{"type":"client","id":"u1"},"order":{"id":"o2","user_id":"u1","status":"issued"},"source":"pvz-api"}`))

	p := &fakeProducer{failN: 3}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	_ = Run(ctx, repo, p, smallCfg(), Validate)

	repo.mu.Lock()
	defer repo.mu.Unlock()
	if repo.recs[id].status != "FAILED" || repo.recs[id].err != "NO_ATTEMPTS_LEFT" {
		t.Fatalf("expected FAILED/NO_ATTEMPTS_LEFT, got %q/%q", repo.recs[id].status, repo.recs[id].err)
	}
}
