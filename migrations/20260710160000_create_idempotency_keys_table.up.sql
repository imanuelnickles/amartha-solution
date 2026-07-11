CREATE TABLE idempotency_keys (
    key         TEXT PRIMARY KEY,
    response    JSONB,
    created_at  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now()
);
