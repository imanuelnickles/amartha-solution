package repository

import (
	"context"
	"errors"

	"github.com/imanuelnickles/amartha-solution/internal/db"
	"github.com/imanuelnickles/amartha-solution/internal/entity"
	"github.com/jmoiron/sqlx"
)

type loanRepository struct {
	DB db.Querier
}

type LoanRepository interface {
	InsertNewLoan(ctx context.Context, e *entity.Loan) error
	GetLoanByID(ctx context.Context, loanID uint64) (*entity.Loan, error)
	GetLoanByIDForUpdate(ctx context.Context, loanID uint64) (*entity.Loan, error)
	UpdateLoanApprovalProof(ctx context.Context, e *entity.Loan) error
	UpdateLoanDisbursement(ctx context.Context, e *entity.Loan) error
	UpdateLoanInvested(ctx context.Context, loanID uint64, agreementLetterLink string) error
	WithTx(tx *sqlx.Tx) LoanRepository
}

func NewLoanRepository(db *db.DB) LoanRepository {
	return &loanRepository{DB: db}
}

func (r *loanRepository) WithTx(tx *sqlx.Tx) LoanRepository {
	return &loanRepository{DB: tx}
}

func (r *loanRepository) InsertNewLoan(ctx context.Context, e *entity.Loan) error {
	query := `
		INSERT INTO loans (borrower_id, amount, rate, roi, duration, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, now(), now())
		RETURNING id, created_at, updated_at`

	return r.DB.QueryRowxContext(ctx, query, e.BorrowerID, e.Amount, e.Rate, e.ROI, e.Duration, e.Status).
		Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt)
}

func (r *loanRepository) GetLoanByID(ctx context.Context, loanID uint64) (*entity.Loan, error) {
	query := `
		SELECT id, borrower_id, amount, rate, roi, duration, status, staff_id, COALESCE(agreement_letter_link, ''), created_at, updated_at
		FROM loans
		WHERE id = $1`

	e := &entity.Loan{}
	err := r.DB.QueryRowxContext(ctx, query, loanID).
		Scan(&e.ID, &e.BorrowerID, &e.Amount, &e.Rate, &e.ROI, &e.Duration, &e.Status, &e.StaffID, &e.AgreementLetterLink, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return e, nil
}

func (r *loanRepository) GetLoanByIDForUpdate(ctx context.Context, loanID uint64) (*entity.Loan, error) {
	query := `
		SELECT id, borrower_id, amount, rate, roi, duration, status, COALESCE(agreement_letter_link, ''), created_at, updated_at
		FROM loans
		WHERE id = $1
		FOR UPDATE`

	e := &entity.Loan{}
	err := r.DB.QueryRowxContext(ctx, query, loanID).
		Scan(&e.ID, &e.BorrowerID, &e.Amount, &e.Rate, &e.ROI, &e.Duration, &e.Status, &e.AgreementLetterLink, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return e, nil
}

func (r *loanRepository) UpdateLoanInvested(ctx context.Context, loanID uint64, agreementLetterLink string) error {
	query := `
		UPDATE loans
		SET status = $1, agreement_letter_link = $2, updated_at = now()
		WHERE id = $3`

	res, err := r.DB.ExecContext(ctx, query, entity.StatusInvested, agreementLetterLink, loanID)
	if err != nil {
		return err
	}

	affectedRows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affectedRows == 0 {
		return errors.New("loan not found")
	}

	return nil
}

func (r *loanRepository) UpdateLoanApprovalProof(ctx context.Context, e *entity.Loan) error {
	query := `
		UPDATE loans
		SET
			staff_id = $1,
			status = $2,
			staff_proof_image_path = $3,
			approval_date = $4,
			updated_at = now()
		WHERE id = $5`

	res, err := r.DB.ExecContext(ctx, query, e.StaffID, entity.StatusApproved, e.StaffProofImagePath, e.ApprovalDate, e.ID)
	if err != nil {
		return err
	}

	affectedRows, err := res.RowsAffected()
	if affectedRows == 0 {
		return errors.New("loan not found")
	}

	if err != nil {
		return err
	}
	return nil
}

func (r *loanRepository) UpdateLoanDisbursement(ctx context.Context, e *entity.Loan) error {
	query := `
		UPDATE loans
		SET
			status = $1,
			borrower_signature_image_path = $2,
			disbursement_date = $3,
			updated_at = now()
		WHERE id = $4`
	res, err := r.DB.ExecContext(ctx, query, entity.StatusDisbursed, e.BorrowerSignatureImagePath, e.DisbursementDate, e.ID)
	if err != nil {
		return err
	}

	affectedRows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affectedRows == 0 {
		return errors.New("loan not found")
	}

	return nil
}
