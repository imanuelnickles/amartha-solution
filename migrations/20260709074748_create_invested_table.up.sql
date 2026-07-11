CREATE TABLE IF NOT EXISTS invested (
    id           BIGSERIAL PRIMARY KEY,
    investor_id  BIGINT NOT NULL,
    loan_id      BIGINT NOT NULL,
    amount       BIGINT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_invested_investor_id ON invested (investor_id);
CREATE INDEX IF NOT EXISTS idx_invested_loan_id ON invested (loan_id);
