package repository

import (
	"context"
	"errors"

	"github.com/imanuelnickles/amartha-solution/internal/db"
	"github.com/imanuelnickles/amartha-solution/internal/entity"
)

type loanRepository struct {
	DB *db.DB
}

type LoanRepository interface {
	InsertNewLoan(ctx context.Context, e *entity.Loan) error
	GetLoanByID(ctx context.Context, loanID uint64) (*entity.Loan, error)
	UpdateLoanApprovalProof(ctx context.Context, staffID, loanID uint64, proofImagePath string) error
}

func NewLoanRepository(db *db.DB) LoanRepository {
	return &loanRepository{DB: db}
}

func (r *loanRepository) InsertNewLoan(ctx context.Context, e *entity.Loan) error {
	query := `
		INSERT INTO loans (borrower_id, amount, rate, duration, status, proposed_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, now(), now())
		RETURNING id, created_at, updated_at`

	return r.DB.QueryRowxContext(ctx, query, e.BorrowerID, e.Amount, e.Rate, e.Duration, e.Status, e.ProposeDate).
		Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt)
}

func (r *loanRepository) GetLoanByID(ctx context.Context, loanID uint64) (*entity.Loan, error) {
	query := `
		SELECT id, borrower_id, amount, rate, duration, status, proposed_date, created_at, updated_at
		FROM loans
		WHERE id = $1`

	e := &entity.Loan{}
	err := r.DB.QueryRowxContext(ctx, query, loanID).
		Scan(&e.ID, &e.BorrowerID, &e.Amount, &e.Rate, &e.Duration, &e.Status, &e.ProposeDate, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return e, nil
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
