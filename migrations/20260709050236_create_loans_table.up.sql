CREATE TABLE IF NOT EXISTS loans (
    id           BIGSERIAL PRIMARY KEY,
    borrower_id  BIGINT NOT NULL,
    amount       BIGINT NOT NULL,
    rate         INTEGER NOT NULL,
    duration     INTEGER NOT NULL,
    status       TEXT NOT NULL DEFAULT 'proposed',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_loans_borrower_id ON loans (borrower_id);
CREATE INDEX IF NOT EXISTS idx_loans_status ON loans (status);
