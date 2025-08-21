-- +goose Up
ALTER TABLE outbox
  ADD COLUMN IF NOT EXISTS attempts INT NOT NULL DEFAULT 0,
  ADD COLUMN IF NOT EXISTS last_attempt_at TIMESTAMP NULL;

CREATE INDEX IF NOT EXISTS idx_outbox_processing_due
  ON outbox (status, last_attempt_at);

-- +goose Down
DROP INDEX IF EXISTS idx_outbox_processing_due;
ALTER TABLE outbox
  DROP COLUMN IF EXISTS last_attempt_at,
  DROP COLUMN IF EXISTS attempts;
