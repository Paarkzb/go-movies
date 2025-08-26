package services

import (
	"fmt"
	"log/slog"
)

type BrokerProvider interface {
	SendNotificationMessage(key []byte, msg []byte) error
}

type BrokersService struct {
	log            *slog.Logger
	brokerProvider BrokerProvider
}

func NewBrokersService(log *slog.Logger, brokerProvider BrokerProvider) *BrokersService {
	return &BrokersService{
		log:            log,
		brokerProvider: brokerProvider,
	}
}

func (b *BrokersService) SendNotificationMessage(key []byte, msg []byte) error {
	const op = "BrokersService.SendNotificationMessage"

	log := b.log.With(slog.String("op", op))

	log.Info("sending notification message")

	err := b.brokerProvider.SendNotificationMessage(key, msg)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("notification message sent")

	return nil
}
