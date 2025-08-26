package broker

import (
	"context"
	"errors"
	"log/slog"
	"movies-notification.paarkz/internal/domain/models"
)

var (
	ErrClosedConsumer = errors.New("consumer closed")
)

type MessageHandler interface {
	HandleNotificationMessage(key string, message models.NotificationMessage)
}

type ConsumerProvider interface {
	Consume(log *slog.Logger, ctx context.Context, topics []string, handler MessageHandler) error
}

type Consumer struct {
	log            *slog.Logger
	consumer       ConsumerProvider
	messageHandler MessageHandler
}

func NewConsumer(log *slog.Logger, consumerProvider ConsumerProvider, handler MessageHandler) *Consumer {
	return &Consumer{
		log:            log,
		consumer:       consumerProvider,
		messageHandler: handler,
	}
}

func (c *Consumer) Run(ctx context.Context) {
	if err := c.consumer.Consume(c.log, ctx, []string{"notifications"}, c.messageHandler); err != nil {
		if errors.Is(err, ErrClosedConsumer) {
			return
		}

		panic("error from consumer: " + err.Error())
	}
}
