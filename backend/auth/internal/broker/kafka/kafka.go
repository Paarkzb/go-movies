package kafka

import (
	"fmt"
	"github.com/IBM/sarama"
	"movies-auth.paarkz/internal/config"
	"time"
)

func NewProducer(cfg *config.Config) (sarama.SyncProducer, error) {
	const op = "NewProducer"

	saramaConfig := sarama.NewConfig()
	saramaConfig.Producer.Return.Successes = true

	saramaConfig.Producer.Idempotent = true
	saramaConfig.Producer.RequiredAcks = sarama.WaitForAll
	saramaConfig.Net.MaxOpenRequests = 1

	saramaConfig.Producer.Retry.Max = 5
	saramaConfig.Producer.Retry.Backoff = 100 * time.Millisecond

	//saramaConfig.Producer.Transaction.ID = fmt.Sprintf("%s_%d", "auth_producer", time.Now().UnixNano())

	producer, err := sarama.NewSyncProducer(cfg.Kafka.Brokers, saramaConfig)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return producer, nil
}
