-- +goose Up
CREATE TYPE outbox_status AS ENUM ('CREATED', 'PROCESSING', 'COMPLETED', 'FAILED');

CREATE TABLE outbox (
    id UUID PRIMARY KEY,
    payload JSONB NOT NULL,
    status outbox_status NOT NULL DEFAULT 'CREATED',
    error TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    sent_at TIMESTAMP
);

-- +goose Down
DROP TABLE IF EXISTS outbox;
DROP TYPE IF EXISTS outbox_status; 