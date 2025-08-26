package services

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"movies-auth.paarkz/internal/domain/models"
	"time"
)

type TokenProvider interface {
	Insert(token *models.Token) error
	DeleteAllForUser(scope string, userID int) error
}

type TokensService struct {
	log           *slog.Logger
	tokenProvider TokenProvider
}

func NewTokensService(log *slog.Logger, tokenProvider TokenProvider) *TokensService {
	return &TokensService{
		log:           log,
		tokenProvider: tokenProvider,
	}
}

func (s TokensService) New(userID int, ttl time.Duration, scope string) (*models.Token, error) {
	const op = "TokensService.New"

	log := s.log.With(
		slog.String("op", op),
		slog.Int("user_id", userID),
		slog.String("scope", scope),
		slog.String("ttl", ttl.String()),
	)

	log.Info("Inserting new token")

	token := generateToken(userID, ttl, scope)

	err := s.tokenProvider.Insert(token)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("Token inserted")

	return token, nil
}

func (s TokensService) DeleteAllForUser(scope string, userID int) error {
	const op = "TokensService.DeleteAllForUser"

	log := s.log.With(slog.String("op", op), slog.Int("user_id", userID), slog.String("scope", scope))

	log.Info("Deleting tokens")

	err := s.tokenProvider.DeleteAllForUser(scope, userID)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func generateToken(userID int, ttl time.Duration, scope string) *models.Token {
	token := &models.Token{
		Plaintext: rand.Text(),
		UserID:    userID,
		Expiry:    time.Now().Add(ttl),
		Scope:     scope,
	}

	hash := sha256.Sum256([]byte(token.Plaintext))
	token.Hash = hash[:]

	return token
}
