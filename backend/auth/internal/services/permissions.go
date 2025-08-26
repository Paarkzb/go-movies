package services

import (
	"fmt"
	"log/slog"
	"movies-auth.paarkz/internal/domain/models"
)

type PermissionProvider interface {
	GetAllForUser(userID int) (models.Permissions, error)
	AddForUser(userID int, permissions ...string) error
}

type PermissionsService struct {
	log                *slog.Logger
	permissionProvider PermissionProvider
}

func NewPermissionService(log *slog.Logger, permissionProvider PermissionProvider) *PermissionsService {
	return &PermissionsService{
		log:                log,
		permissionProvider: permissionProvider,
	}
}

func (s *PermissionsService) GetAllForUser(userID int) (models.Permissions, error) {
	const op = "PermissionService.GetAllForUser"

	log := s.log.With(slog.String("op", op), slog.Int("user_id", userID))

	log.Info("Receiving all permissions")

	permissions, err := s.permissionProvider.GetAllForUser(userID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("Permissions received")

	return permissions, nil
}

func (s *PermissionsService) AddForUser(userID int, permissions ...string) error {
	const op = "PermissionService.AddForUser"

	log := s.log.With(slog.String("op", op), slog.Int("user_id", userID), slog.Any("permissions", permissions))

	log.Info("Adding permissions")

	err := s.permissionProvider.AddForUser(userID, permissions...)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("Permissions added")

	return nil
}
