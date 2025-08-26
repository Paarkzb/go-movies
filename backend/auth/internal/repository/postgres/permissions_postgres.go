package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/lib/pq"
	"movies-auth.paarkz/internal/domain/models"
	"time"
)

type PermissionsPostgres struct {
	db *sql.DB
}

func NewPermissionsPostgres(db *sql.DB) PermissionsPostgres {
	return PermissionsPostgres{
		db: db,
	}
}

// GetAllForUser returns all permissions codes for a specific user.
func (p PermissionsPostgres) GetAllForUser(userID int) (models.Permissions, error) {
	const op = "PermissionsPostgres.GetAllForUser"

	query := `
			SELECT permissions.code 
			FROM permissions
			INNER JOIN users_permissions ON permissions.id = users_permissions.permission_id
			INNER JOIN users ON users_permissions.user_id = users.id
			WHERE users.id = $1`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := p.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var permissions models.Permissions

	for rows.Next() {
		var permission string
		err = rows.Scan(&permission)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		permissions = append(permissions, permission)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return permissions, nil
}

func (p PermissionsPostgres) AddForUser(userID int, permissions ...string) error {
	const op = "PermissionsPostgres.AddForUser"

	query := `
		INSERT INTO users_permissions (user_id, permission_id)
		SELECT $1, permissions.id FROM permissions WHERE permissions.code = ANY($2)`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := p.db.ExecContext(ctx, query, userID, pq.Array(permissions))
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
