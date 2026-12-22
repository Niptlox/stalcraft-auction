package producer

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/segmentio/kafka-go"
)

func NewWriter(brokers []string, topic string) *kafka.Writer {
	return &kafka.Writer{
		Addr: kafka.TCP(brokers...), Topic: topic, Balancer: &kafka.Hash{},
		AllowAutoTopicCreation: true, RequiredAcks: kafka.RequireAll, WriteTimeout: 10 * time.Second,
		BatchTimeout: 100 * time.Millisecond, MaxAttempts: 3, BatchBytes: 16 * 1024 * 1024,
	}
}

type MessageWriter interface {
	WriteMessages(context.Context, ...kafka.Message) error
}

type Publisher struct{ writer MessageWriter }

func New(writer MessageWriter) *Publisher { return &Publisher{writer: writer} }

func (p *Publisher) Publish(ctx context.Context, requestID string, tasks []models.HistoryRequest) error {
	payload, err := json.Marshal(tasks)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return p.writer.WriteMessages(ctx, kafka.Message{Key: []byte(requestID), Value: payload,
		Headers: []kafka.Header{{Key: "request_id", Value: []byte(requestID)}}})
}
