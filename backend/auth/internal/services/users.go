package services

import (
	"fmt"
	"log/slog"
	"movies-auth.paarkz/internal/domain/models"
)

type UserProvider interface {
	Insert(user *models.User) error
	GetByEmail(email string) (*models.User, error)
	Update(user *models.User) error
	GetForToken(tokenScope, tokenPlaintext string) (*models.User, error)
}

type UsersService struct {
	log          *slog.Logger
	userProvider UserProvider
}

func NewUsersService(logger *slog.Logger, userProvider UserProvider) *UsersService {
	return &UsersService{
		log:          logger,
		userProvider: userProvider,
	}
}

func (s UsersService) Insert(user *models.User) error {
	const op = "UserService.Insert"

	log := s.log.With(slog.String("op", op), slog.Int("user_id", user.ID))

	log.Info("Inserting user")

	err := s.userProvider.Insert(user)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("Inserted user")

	return nil
}

func (s UsersService) GetByEmail(email string) (*models.User, error) {
	const op = "UserService.GetByEmail"

	log := s.log.With(slog.String("op", op), slog.String("email", email))

	log.Info("Receiving user by email")

	user, err := s.userProvider.GetByEmail(email)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}

func (s UsersService) Update(user *models.User) error {
	const op = "UserService.Update"

	log := s.log.With(slog.String("op", op), slog.Int("user_id", user.ID))

	log.Info("Updating user")

	err := s.userProvider.Update(user)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("Updated user")

	return nil
}

func (s UsersService) GetForToken(tokenScope, tokenPlaintext string) (*models.User, error) {
	const op = "UsersService.GetForToken"

	log := s.log.With(slog.String("op", op), slog.String("token_scope", tokenScope))

	log.Info("Getting user by token")

	user, err := s.userProvider.GetForToken(tokenScope, tokenPlaintext)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}
