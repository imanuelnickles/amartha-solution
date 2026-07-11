package repository

import (
	"context"

	"github.com/imanuelnickles/amartha-solution/internal/db"
	"github.com/imanuelnickles/amartha-solution/internal/entity"
	"github.com/jmoiron/sqlx"
)

type lendRepository struct {
	DB db.Querier
}

type LendRepository interface {
	InsertInvest(ctx context.Context, lend *entity.Lend) error
	SumInvestedByLoanID(ctx context.Context, loanID uint64) (uint64, error)
	GetInvestorsByLoanID(ctx context.Context, loanID uint64) ([]entity.Lend, error)
	GetInvestedAmount(ctx context.Context, investorID, loanID uint64) (uint64, error)
	WithTx(tx *sqlx.Tx) LendRepository
}

func NewLendRepository(db *db.DB) LendRepository {
	return &lendRepository{DB: db}
}

func (r *lendRepository) WithTx(tx *sqlx.Tx) LendRepository {
	return &lendRepository{DB: tx}
}

func (r *lendRepository) InsertInvest(ctx context.Context, lend *entity.Lend) error {
	query := `
		INSERT INTO invested (investor_id, loan_id, amount, created_at, updated_at)
		VALUES ($1, $2, $3, now(), now())`

	_, err := r.DB.ExecContext(ctx, query, lend.InvestorID, lend.LoanID, lend.Amount)
	return err
}

func (r *lendRepository) SumInvestedByLoanID(ctx context.Context, loanID uint64) (uint64, error) {
	query := `SELECT COALESCE(SUM(amount), 0) FROM invested WHERE loan_id = $1`

	var total uint64
	if err := r.DB.QueryRowxContext(ctx, query, loanID).Scan(&total); err != nil {
		return 0, err
	}

	return total, nil
}

func (r *lendRepository) GetInvestedAmount(ctx context.Context, investorID, loanID uint64) (uint64, error) {
	query := `SELECT COALESCE(SUM(amount), 0) FROM invested WHERE investor_id = $1 AND loan_id = $2`

	var total uint64
	if err := r.DB.QueryRowxContext(ctx, query, investorID, loanID).Scan(&total); err != nil {
		return 0, err
	}

	return total, nil
}

func (r *lendRepository) GetInvestorsByLoanID(ctx context.Context, loanID uint64) ([]entity.Lend, error) {
	query := `
		SELECT investor_id, SUM(amount) AS amount
		FROM invested
		WHERE loan_id = $1
		GROUP BY investor_id`

	rows, err := r.DB.QueryxContext(ctx, query, loanID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lends []entity.Lend
	for rows.Next() {
		lend := entity.Lend{LoanID: loanID}
		if err := rows.Scan(&lend.InvestorID, &lend.Amount); err != nil {
			return nil, err
		}
		lends = append(lends, lend)
	}

	return lends, rows.Err()
}
