package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type OutboxRepo struct{ db *sql.DB }

func NewOutboxRepo(db *sql.DB) *OutboxRepo { return &OutboxRepo{db: db} }

func (r *OutboxRepo) LockCreated(ctx context.Context, limit int) ([]uuid.UUID, [][]byte, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
		SELECT id, payload
		  FROM outbox
		 WHERE status='CREATED'
		 FOR UPDATE SKIP LOCKED
		 LIMIT $1
	`, limit)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var ids []uuid.UUID
	var payloads [][]byte
	for rows.Next() {
		var id uuid.UUID
		var p json.RawMessage
		if err := rows.Scan(&id, &p); err != nil {
			return nil, nil, err
		}
		ids = append(ids, id)
		payloads = append(payloads, []byte(p))
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	if len(ids) == 0 {
		if err := tx.Commit(); err != nil {
			return nil, nil, err
		}
		return nil, nil, nil
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE outbox
		   SET status='PROCESSING'
		 WHERE id = ANY($1) AND status='CREATED'
	`, pqUUIDArray(ids)); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	return ids, payloads, nil
}

func (r *OutboxRepo) LockProcessingDue(ctx context.Context, limit int, cooldown time.Duration, maxAttempts int) ([]uuid.UUID, [][]byte, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
		SELECT id, payload
		  FROM outbox
		 WHERE status='PROCESSING'
		   AND attempts < $1
		   AND (last_attempt_at IS NULL OR last_attempt_at <= now() - $2::interval)
		 FOR UPDATE SKIP LOCKED
		 LIMIT $3
	`, maxAttempts, interval(cooldown), limit)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var ids []uuid.UUID
	var payloads [][]byte
	for rows.Next() {
		var id uuid.UUID
		var p json.RawMessage
		if err := rows.Scan(&id, &p); err != nil {
			return nil, nil, err
		}
		ids = append(ids, id)
		payloads = append(payloads, []byte(p))
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	if len(ids) == 0 {
		if err := tx.Commit(); err != nil {
			return nil, nil, err
		}
		return nil, nil, nil
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE outbox
		   SET last_attempt_at = now()
		 WHERE id = ANY($1)
	`, pqUUIDArray(ids)); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	return ids, payloads, nil
}

func (r *OutboxRepo) MarkCompleted(ctx context.Context, ids []uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE outbox
		   SET status='COMPLETED', sent_at=now(), error=NULL
		 WHERE id = ANY($1)
	`, pqUUIDArray(ids))
	return err
}

func (r *OutboxRepo) MarkAttemptFailed(ctx context.Context, ids []uuid.UUID, cause error, maxAttempts int) error {
	if cause == nil {
		cause = errors.New("send failed")
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE outbox
		   SET attempts = attempts + 1,
		       last_attempt_at = now(),
		       status = CASE WHEN attempts + 1 >= $2 THEN 'FAILED' ELSE status END,
		       error  = CASE WHEN attempts + 1 >= $2 THEN 'NO_ATTEMPTS_LEFT' ELSE $3 END
		 WHERE id = ANY($1)
	`, pqUUIDArray(ids), maxAttempts, cause.Error())
	return err
}

func pqUUIDArray(ids []uuid.UUID) interface{} {
	arr := make([]string, len(ids))
	for i, id := range ids {
		arr[i] = id.String()
	}
	return pq.StringArray(arr)
}

func interval(d time.Duration) string {
	sec := int(d / time.Second)
	if sec <= 0 {
		sec = 1
	}
	return fmt.Sprintf("%d seconds", sec)
}
