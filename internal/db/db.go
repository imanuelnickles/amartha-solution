package db

import (
	"context"
	"database/sql"
	"time"

	"github.com/imanuelnickles/amartha-solution/internal/config"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type DB struct {
	*sqlx.DB
}

type Querier interface {
	QueryRowxContext(ctx context.Context, query string, args ...any) *sqlx.Row
	QueryxContext(ctx context.Context, query string, args ...any) (*sqlx.Rows, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type Transactor interface {
	BeginTxx(ctx context.Context, opts *sql.TxOptions) (*sqlx.Tx, error)
}

func NewDB(cfg config.DBConfig) *DB {
	db := sqlx.MustConnect(cfg.Driver, cfg.DataSourceName())
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxIdleTime(time.Duration(cfg.MaxIdleTime) * time.Minute)
	db.SetConnMaxLifetime(time.Duration(cfg.MaxLifeTime) * time.Minute)

	return &DB{db}
}
