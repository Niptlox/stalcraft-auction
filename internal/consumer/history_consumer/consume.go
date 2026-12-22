package historyconsumer

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/Niptlox/stalcraft-auction/internal/consumer"
	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/segmentio/kafka-go"
)

type Processor interface {
	Handle(context.Context, string, []models.HistoryRequest) error
}

type Consumer struct{ processor Processor }

func New(p Processor) *Consumer { return &Consumer{processor: p} }

func (c *Consumer) Consume(ctx context.Context, brokers []string, topic, group string) error {
	return consumer.Run(ctx, brokers, topic, group, c.Handle)
}

func (c *Consumer) Handle(ctx context.Context, msg kafka.Message) error {
	var batch []models.HistoryRequest
	if err := json.Unmarshal(msg.Value, &batch); err != nil {
		slog.Warn("invalid history JSON", "error", err)
		return nil
	}
	return c.processor.Handle(ctx, consumer.RequestID(msg), batch)
}
