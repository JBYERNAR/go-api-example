CREATE TABLE IF NOT EXISTS orders (
    id BIGSERIAL PRIMARY KEY,
    client_name TEXT NOT NULL,
    phone TEXT NOT NULL,
    address TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('NEW', 'PICKED_UP', 'IN_PROGRESS', 'READY', 'DELIVERED')),
    price BIGINT NOT NULL CHECK (price > 0),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_orders_status_updated_at ON orders (status, updated_at);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders (created_at DESC);
