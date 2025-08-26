package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"movies-auth.paarkz/internal/domain/models"
	"time"
)

type TokenPostgres struct {
	db *sql.DB
}

func NewTokenPostgres(db *sql.DB) TokenPostgres {
	return TokenPostgres{
		db: db,
	}
}

func (m TokenPostgres) Insert(token *models.Token) error {
	const op = "TokenPostgres.Insert"

	query := `INSERT INTO tokens(hash, user_id, expiry, scope) VALUES($1, $2, $3, $4)`

	args := []any{token.Hash, token.UserID, token.Expiry, token.Scope}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := m.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (m TokenPostgres) DeleteAllForUser(scope string, userID int) error {
	const op = "TokenPostgres.DeleteAllForUser"

	query := `DELETE FROM tokens WHERE scope = $1 AND user_id = $2`

	args := []any{scope, userID}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := m.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
