package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// NewPostgresDB returns a sql.DB connection pool.
func NewPostgresDB(dsn string, maxOpenCons int, maxIdleCons int, maxIdleTime time.Duration) (*sql.DB, error) {
	const op = "NewPostgresDB"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(maxOpenCons)
	db.SetMaxIdleConns(maxIdleCons)
	db.SetConnMaxIdleTime(maxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return db, nil
}
