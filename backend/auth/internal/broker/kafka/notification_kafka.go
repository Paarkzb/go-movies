package kafka

import (
	"fmt"
	"github.com/IBM/sarama"
)

type NotificationKafka struct {
	producer sarama.SyncProducer
}

func NewNotificationKafka(producer sarama.SyncProducer) NotificationKafka {
	return NotificationKafka{
		producer: producer,
	}
}

func (b NotificationKafka) SendNotificationMessage(key []byte, message []byte) error {
	const op = "NotificationKafka.SendNotificationMessage"

	msg := &sarama.ProducerMessage{
		Topic: "notifications",
		Key:   sarama.StringEncoder(key),
		Value: sarama.ByteEncoder(message),
	}

	_, _, err := b.producer.SendMessage(msg)
	if err != nil {
		return fmt.Errorf("%s, %w", op, err)
	}

	return nil
}
