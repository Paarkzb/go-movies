package postgres

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"movies-auth.paarkz/internal/domain/models"
	"movies-auth.paarkz/internal/repository"
	"time"
)

type UserPostgres struct {
	db *sql.DB
}

func NewUserPostgres(db *sql.DB) UserPostgres {
	return UserPostgres{
		db: db,
	}
}

func (m UserPostgres) Insert(user *models.User) error {
	const op = "UserPostgres.Insert"

	query := `
		INSERT INTO users (name, email, password_hash, activated)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, version`

	args := []any{user.Name, user.Email, user.Password.Hash, user.Activated}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&user.ID, &user.CreatedAt, &user.Version)
	if err != nil {
		switch {
		case err.Error() == `pq: duplicate key value violates unique constraint "users_email_key"` ||
			err.Error() == `pq: повторяющееся значение ключа нарушает ограничение уникальности "users_email_key"`:
			return fmt.Errorf("%s: %w", op, repository.ErrDuplicateEmail)
		default:
			return fmt.Errorf("%s: %w", op, err)
		}
	}

	return nil
}

func (m UserPostgres) GetByEmail(email string) (*models.User, error) {
	const op = "UserPostgres.GetByEmail"

	query := `
		SELECT id, created_at, name, email, password_hash, activated, version
		FROM users
		WHERE email = $1`

	var user models.User

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID, &user.CreatedAt, &user.Name,
		&user.Email, &user.Password.Hash, &user.Activated, &user.Version)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, fmt.Errorf("%s: %w", op, repository.ErrRecordNotFound)
		default:
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	return &user, nil
}

func (m UserPostgres) Update(user *models.User) error {
	const op = "UserPostgres.Update"

	query := `
		UPDATE users
		SET name = $1, email = $2, password_hash = $3, activated = $4, version = version + 1
		WHERE id = $5 AND version = $6
		RETURNING version`

	args := []any{user.Name, user.Email, user.Password.Hash, user.Activated, user.ID, user.Version}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&user.Version)
	if err != nil {
		switch {
		case err.Error() == `pq: duplicate key value violates unique constraint "users_email_key"`:
			return fmt.Errorf("%s: %w", op, repository.ErrDuplicateEmail)
		case errors.Is(err, sql.ErrNoRows):
			return fmt.Errorf("%s: %w", op, repository.ErrEditConflict)
		default:
			return fmt.Errorf("%s: %w", op, err)
		}
	}

	return nil
}

func (m UserPostgres) GetForToken(tokenScope, tokenPlaintext string) (*models.User, error) {
	const op = "UserPostgres.GetForToken"

	tokenHash := sha256.Sum256([]byte(tokenPlaintext))

	query := `
		SELECT users.id, users.created_at, users.name, users.email, users.password_hash, users.activated, version
		FROM users
		INNER JOIN tokens ON tokens.user_id = users.id
		WHERE tokens.hash = $1 AND tokens.scope = $2 AND tokens.expiry > $3`

	args := []any{tokenHash[:], tokenScope, time.Now()}

	var user models.User

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(
		&user.ID, &user.CreatedAt, &user.Name,
		&user.Email, &user.Password.Hash, &user.Activated, &user.Version)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, fmt.Errorf("%s: %w", op, repository.ErrRecordNotFound)
		default:
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	return &user, nil
}
