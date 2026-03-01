CREATE TABLE IF NOT EXISTS idempotency_keys (
    key         VARCHAR(64) PRIMARY KEY,
    status      VARCHAR(20) NOT NULL DEFAULT 'created',
    response    BYTEA,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at  TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_idem_expires ON idempotency_keys (expires_at);
