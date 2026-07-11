package repository

import (
	"context"
	"fmt"

	"github.com/imanuelnickles/amartha-solution/internal/db"
	"github.com/jmoiron/sqlx"
)

const (
	IdempotencyScopeProposeLoan = "propose_loan"
	IdempotencyScopeLend        = "lend"
)

type idempotencyRepository struct {
	DB db.Querier
}

type IdempotencyRepository interface {
	ReserveKey(ctx context.Context, scope, key string) (bool, error)
	GetResponse(ctx context.Context, scope, key string) ([]byte, error)
	SaveResponse(ctx context.Context, scope, key string, response []byte) error
	WithTx(tx *sqlx.Tx) IdempotencyRepository
}

func NewIdempotencyRepository(db *db.DB) IdempotencyRepository {
	return &idempotencyRepository{DB: db}
}

func (r *idempotencyRepository) WithTx(tx *sqlx.Tx) IdempotencyRepository {
	return &idempotencyRepository{DB: tx}
}

func scopedKey(scope, key string) string {
	return fmt.Sprintf("%s:%s", scope, key)
}

func (r *idempotencyRepository) ReserveKey(ctx context.Context, scope, key string) (bool, error) {
	query := `
		INSERT INTO idempotency_keys (key)
		VALUES ($1)
		ON CONFLICT (key) DO NOTHING`

	res, err := r.DB.ExecContext(ctx, query, scopedKey(scope, key))
	if err != nil {
		return false, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}

	return affected == 1, nil
}

func (r *idempotencyRepository) GetResponse(ctx context.Context, scope, key string) ([]byte, error) {
	query := `SELECT response FROM idempotency_keys WHERE key = $1`

	var response []byte
	if err := r.DB.QueryRowxContext(ctx, query, scopedKey(scope, key)).Scan(&response); err != nil {
		return nil, err
	}

	return response, nil
}

func (r *idempotencyRepository) SaveResponse(ctx context.Context, scope, key string, response []byte) error {
	query := `UPDATE idempotency_keys SET response = $2 WHERE key = $1`

	_, err := r.DB.ExecContext(ctx, query, scopedKey(scope, key), response)
	return err
}
