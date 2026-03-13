package db

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/miyazi/trip-planner/apps/api/internal/config"
)

type DB struct {
	*sqlx.DB
}

func New(cfg *config.Config) (*DB, error) {
	sqlxDB, err := sqlx.Connect("mysql", cfg.DSN())
	if err != nil {
		return nil, err
	}
	sqlxDB.SetMaxOpenConns(25)
	sqlxDB.SetMaxIdleConns(5)
	return &DB{sqlxDB}, nil
}

func (d *DB) SqlDB() *sql.DB {
	return d.DB.DB
}
