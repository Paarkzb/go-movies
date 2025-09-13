package services

import (
	"encoding/json"
	"log/slog"
	"sync"

	"movies-notification.paarkz/internal/domain/models"
	"movies-notification.paarkz/internal/mailer"
)

type BrokerService struct {
	log           *slog.Logger
	mailer        *mailer.Mailer
	processedKeys map[string]bool
	mu            sync.RWMutex
}

func NewBrokerService(log *slog.Logger, mailer *mailer.Mailer) *BrokerService {
	return &BrokerService{
		log:           log,
		mailer:        mailer,
		processedKeys: make(map[string]bool),
		mu:            sync.RWMutex{},
	}
}

func (s *BrokerService) HandleNotificationMessage(key string, message models.NotificationMessage) {
	const op = "BrokerService.HandleNotificationMessage"

	log := s.log.With(slog.String("op", op), slog.String("key", key))

	log.Info("new message", "key", key, "msg", message)

	s.mu.RLock()
	_, ok := s.processedKeys[key]
	if !ok {
		log.Warn("message already processed", "key", key)
		return
	}
	s.mu.Unlock()

	payloadBytes, err := json.Marshal(message.Payload)
	if err != nil {
		log.Error(err.Error())
	}

	var notificationPayload models.NotificationPayload
	err = json.Unmarshal(payloadBytes, &notificationPayload)
	if err != nil {
		log.Error(err.Error())
	}

	templateFile := ""

	switch message.Type {
	case models.RegisterUserType:
		templateFile = "user_welcome.tmpl"
	case models.CreateActivationTokenType:
		templateFile = "token_activation.tmpl"
	case models.CreatePasswordResetTokenType:
		templateFile = "token_password_reset.tmpl"
	default:
		log.Error("unknown message type")
	}

	log.Info("sending email message")

	err = s.mailer.Send(notificationPayload.Email, templateFile, notificationPayload)
	if err != nil {
		s.log.Error("sending mail error", "op", op, "err", err)
	}

	log.Info("message sent")

	s.mu.Lock()
	s.processedKeys[key] = true
	s.mu.Unlock()
}
