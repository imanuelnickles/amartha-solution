package repository

import (
	"context"
	"errors"
	"time"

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
	UpdateLoanApprovalProof(ctx context.Context, staffID, loanID uint64, proofImagePath string) error
	UpdateLoanDisbursement(ctx context.Context, staffID, loanID uint64, borrowerSignaturePath string, disbursementDate time.Time) error
	UpdateLoanStatus(ctx context.Context, loanID uint64, status entity.Status) error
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
		INSERT INTO loans (borrower_id, amount, rate, duration, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, now(), now())
		RETURNING id, created_at, updated_at`

	return r.DB.QueryRowxContext(ctx, query, e.BorrowerID, e.Amount, e.Rate, e.Duration, e.Status).
		Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt)
}

func (r *loanRepository) GetLoanByID(ctx context.Context, loanID uint64) (*entity.Loan, error) {
	query := `
		SELECT id, borrower_id, amount, rate, duration, status, created_at, updated_at
		FROM loans
		WHERE id = $1`

	e := &entity.Loan{}
	err := r.DB.QueryRowxContext(ctx, query, loanID).
		Scan(&e.ID, &e.BorrowerID, &e.Amount, &e.Rate, &e.Duration, &e.Status, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return e, nil
}

func (r *loanRepository) GetLoanByIDForUpdate(ctx context.Context, loanID uint64) (*entity.Loan, error) {
	query := `
		SELECT id, borrower_id, amount, rate, duration, status, created_at, updated_at
		FROM loans
		WHERE id = $1
		FOR UPDATE`

	e := &entity.Loan{}
	err := r.DB.QueryRowxContext(ctx, query, loanID).
		Scan(&e.ID, &e.BorrowerID, &e.Amount, &e.Rate, &e.Duration, &e.Status, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return e, nil
}

func (r *loanRepository) UpdateLoanStatus(ctx context.Context, loanID uint64, status entity.Status) error {
	query := `
		UPDATE loans
		SET status = $1, updated_at = now()
		WHERE id = $2`

	res, err := r.DB.ExecContext(ctx, query, status, loanID)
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

func (r *loanRepository) UpdateLoanApprovalProof(ctx context.Context, staffID, loanID uint64, proofImagePath string) error {
	query := `
		UPDATE loans
		SET 
			staff_id = $1,
			status = $2, 
			staff_proof_image_path = $3,
			updated_at = now()
		WHERE id = $4`

	res, err := r.DB.ExecContext(ctx, query, staffID, entity.StatusApproved, proofImagePath, loanID)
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

func (r *loanRepository) UpdateLoanDisbursement(ctx context.Context, staffID, loanID uint64, borrowerSignaturePath string, disbursementDate time.Time) error {
	query := `
		UPDATE loans
		SET
			staff_id = $1,
			status = $2,
			borrower_signature_image_path = $3,
			disbursement_date = $4,
			updated_at = now()
		WHERE id = $5`

	res, err := r.DB.ExecContext(ctx, query, staffID, entity.StatusDisbursed, borrowerSignaturePath, disbursementDate, loanID)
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
