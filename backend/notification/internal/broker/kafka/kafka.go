package kafka

import (
	"fmt"
	"github.com/IBM/sarama"
	"movies-notification.paarkz/internal/config"
)

func NewConsumerGroup(cfg *config.Config) (sarama.ConsumerGroup, error) {
	const op = "NewConsumerGroup"

	saramaConfig := sarama.NewConfig()
	//saramaConfig.Consumer.Return.Errors = true
	saramaConfig.Consumer.Offsets.Initial = sarama.OffsetNewest

	consumer, err := sarama.NewConsumerGroup(cfg.Kafka.Brokers, cfg.Kafka.GroupID, saramaConfig)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return consumer, nil
}
