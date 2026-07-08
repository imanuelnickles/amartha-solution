package db

import (
	"time"

	"github.com/imanuelnickles/amartha-solution/internal/config"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type DB struct {
	*sqlx.DB
}

func NewDB(cfg config.DBConfig) *DB {
	db := sqlx.MustConnect(cfg.Driver, cfg.DataSourceName())
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxIdleTime(time.Duration(cfg.MaxIdleTime) * time.Minute)
	db.SetConnMaxLifetime(time.Duration(cfg.MaxLifeTime) * time.Minute)

	return &DB{db}
}
