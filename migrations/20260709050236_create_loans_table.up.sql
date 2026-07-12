CREATE TABLE IF NOT EXISTS loans (
    id                          BIGSERIAL PRIMARY KEY,
    borrower_id                 BIGINT NOT NULL,
    amount                      BIGINT NOT NULL,
    rate                        INTEGER NOT NULL,
    roi                         INTEGER NOT NULL,
    duration                    INTEGER NOT NULL,
    status                      TEXT NOT NULL,
    staff_id                    BIGINT DEFAULT 0,
    staff_proof_image_path      VARCHAR(255),
    approval_date               DATE,
    borrower_signature_image_path     VARCHAR(255),
    disbursement_date           DATE,
    agreement_letter_link       VARCHAR(255),
    created_at                  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at                  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_loans_borrower_id ON loans (borrower_id);
CREATE INDEX IF NOT EXISTS idx_loans_status ON loans (status);
