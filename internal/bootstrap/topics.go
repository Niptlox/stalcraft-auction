package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Niptlox/stalcraft-auction/config"
	"github.com/segmentio/kafka-go"
)

func prepareTopics(ctx context.Context, cfg *config.Config) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	broker := cfg.Kafka.Brokers[0]
	conn, err := kafka.DialContext(ctx, "tcp", broker)
	if err != nil {
		return fmt.Errorf("connect Kafka: %w", err)
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	if err = conn.SetDeadline(deadline); err != nil {
		return err
	}
	topics := []string{cfg.Kafka.HistoryTopic, cfg.Kafka.ResultTopic}
	for _, topic := range topics {
		err = conn.CreateTopics(kafka.TopicConfig{Topic: topic, NumPartitions: 1, ReplicationFactor: 1})
		if err != nil && !errors.Is(err, kafka.TopicAlreadyExists) {
			return fmt.Errorf("create %s: %w", topic, err)
		}
		leader, err := kafka.DialLeader(ctx, "tcp", broker, topic, 0)
		if err != nil {
			return fmt.Errorf("wait for %s: %w", topic, err)
		}
		leader.Close()
	}
	return nil
}
