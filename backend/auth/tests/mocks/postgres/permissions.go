package mocks

import (
	"movies-auth.paarkz/internal/domain/models"
)

type PermissionPostgres struct{}

func (m PermissionPostgres) GetAllForUser(userID int) (models.Permissions, error) {
	return []string{"movies:read", "movies:write"}, nil
}
func (m PermissionPostgres) AddForUser(userID int, permissions ...string) error {
	return nil
}
