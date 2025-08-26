package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/IBM/sarama"
	"log/slog"
	"movies-notification.paarkz/internal/broker"
	"movies-notification.paarkz/internal/domain/models"
	"sync"
)

type NotificationKafka struct {
	consumerGroup sarama.ConsumerGroup
	wg            *sync.WaitGroup
}

func NewNotificationKafka(consumerGroup sarama.ConsumerGroup, wg *sync.WaitGroup) NotificationKafka {
	return NotificationKafka{
		consumerGroup: consumerGroup,
		wg:            wg,
	}
}

func (b NotificationKafka) Consume(log *slog.Logger, ctx context.Context, topics []string, handler broker.MessageHandler) error {
	const op = "NotificationKafka.Consume"

	consumer := kafkaConsumer{
		log:     log,
		handler: handler,
		wg:      b.wg,
	}

	for {
		if err := b.consumerGroup.Consume(ctx, topics, consumer); err != nil {
			if errors.Is(err, sarama.ErrClosedConsumerGroup) {
				return broker.ErrClosedConsumer
			}

			return fmt.Errorf("%s: %w", op, err)
		}

		if ctx.Err() != nil {
			return nil
		}
	}
}

type kafkaConsumer struct {
	log     *slog.Logger
	handler broker.MessageHandler
	wg      *sync.WaitGroup
}

func (c kafkaConsumer) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (c kafkaConsumer) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (c kafkaConsumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	const op = "NotificationKafka.ConsumeClaim"

	c.log.With(slog.String("op", op))

	c.log.Info("starting kafka consumer group session")

	semaphore := make(chan struct{}, 5)

	for {
		select {
		case message, ok := <-claim.Messages():
			if !ok {
				return errors.New("claim.Messages channel closed")
			}

			c.wg.Add(1)
			go func(message *sarama.ConsumerMessage) {
				defer c.wg.Done()

				semaphore <- struct{}{}
				defer func() { <-semaphore }()

				var notificationMessage models.NotificationMessage
				if err := json.Unmarshal(message.Value, &notificationMessage); err != nil {
					return
				}

				c.handler.HandleNotificationMessage(string(message.Key), notificationMessage)
				session.MarkMessage(message, "")
			}(message)

		case <-session.Context().Done():
			return nil
		}
	}
}
