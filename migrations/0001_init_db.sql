-- +goose Up
CREATE TYPE order_status AS ENUM ('NEW', 'ISSUED', 'RETURNED', 'COMPLETED');

CREATE TABLE orders (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    status order_status NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    returned_at TIMESTAMP,
    package_type TEXT NOT NULL DEFAULT '',
    weight NUMERIC NOT NULL,
    price NUMERIC NOT NULL
);

CREATE TABLE order_history (
    id SERIAL PRIMARY KEY,
    order_id TEXT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    status order_status NOT NULL,
    ts TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX idx_order_history_order_ts ON order_history(order_id, ts DESC);
CREATE INDEX idx_orders_user_id ON orders(user_id);

-- +goose Down
DROP INDEX IF EXISTS idx_orders_user_id;
DROP INDEX IF EXISTS idx_order_history_order_ts;
DROP TABLE IF EXISTS order_history;
DROP TABLE IF EXISTS orders;
DROP TYPE IF EXISTS order_status; 