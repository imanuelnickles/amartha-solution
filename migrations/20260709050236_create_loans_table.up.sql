CREATE TABLE IF NOT EXISTS loans (
    id                          BIGSERIAL PRIMARY KEY,
    borrower_id                 BIGINT NOT NULL,
    amount                      BIGINT NOT NULL,
    rate                        INTEGER NOT NULL,
    duration                    INTEGER NOT NULL,
    status                      TEXT NOT NULL,
    proposed_date               TIMESTAMP WITH TIME ZONE,
    staff_id                    BIGINT DEFAULT 0,
    staff_proof_image_path      VARCHAR(255),
    approval_date               TIMESTAMP WITH TIME ZONE,
    borrower_signature_image_path     VARCHAR(255),
    disbursement_date           TIMESTAMP WITH TIME ZONE,
    created_at                  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at                  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_loans_borrower_id ON loans (borrower_id);
CREATE INDEX IF NOT EXISTS idx_loans_status ON loans (status);
