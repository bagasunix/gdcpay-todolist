CREATE TABLE IF NOT EXISTS idempotency_keys (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    idempotency_key UUID NOT NULL,
    user_id         UUID NOT NULL REFERENCES users(id),
    response_status INT NOT NULL,
    response_body   JSONB NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMPTZ NOT NULL,
    UNIQUE (idempotency_key, user_id)
);

CREATE INDEX idx_idempotency_keys_expires_at ON idempotency_keys (expires_at);
