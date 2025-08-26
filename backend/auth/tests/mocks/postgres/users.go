package mocks

import (
	"movies-auth.paarkz/internal/domain/models"
	"movies-auth.paarkz/internal/repository"
	"time"
)

var mockUser = models.User{
	ID:        1,
	CreatedAt: time.Now(),
	Name:      "Name",
	Email:     "email@example.com",
	Activated: true,
	Version:   1,
}

type UserPostgres struct{}

func (m UserPostgres) Insert(user *models.User) error {
	switch user.Email {
	case "email@example.com":
		return repository.ErrDuplicateEmail
	default:
		return nil
	}
}
func (m UserPostgres) GetByEmail(email string) (*models.User, error) {
	switch email {
	case "email@example.com":
		return &mockUser, nil
	default:
		return nil, repository.ErrRecordNotFound
	}
}
func (m UserPostgres) Update(user *models.User) error {
	if user.Email == "email@example.com" {
		return repository.ErrDuplicateEmail
	}

	if user.ID == 1 && user.Version == 1 {
		return nil
	}

	return repository.ErrEditConflict
}
func (m UserPostgres) GetForToken(tokenScope, tokenPlaintext string) (*models.User, error) {
	return &mockUser, nil
}
