package repository

import (
	"context"

	"github.com/imanuelnickles/amartha-solution/internal/db"
	"github.com/imanuelnickles/amartha-solution/internal/entity"
)

type loanRepository struct {
	DB *db.DB
}

type LoanRepository interface {
	InsertNewLoan(ctx context.Context, e *entity.Loan) error
	GetLoanByID(ctx context.Context, loanID uint64) (*entity.Loan, error)
}

func NewLoanRepository(db *db.DB) LoanRepository {
	return &loanRepository{DB: db}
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
