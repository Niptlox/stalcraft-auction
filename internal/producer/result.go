package producer

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/segmentio/kafka-go"
)

type ResultSender struct{ writer MessageWriter }

func NewResultSender(writer MessageWriter) *ResultSender { return &ResultSender{writer: writer} }

func (s *ResultSender) Send(ctx context.Context, requestID string, result models.HistoryResult) error {

	payload, err := json.Marshal([]models.HistoryResult{result})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return s.writer.WriteMessages(ctx, kafka.Message{
		Key: []byte(requestID), Value: payload,
		Headers: []kafka.Header{{Key: "request_id", Value: []byte(requestID)}},
	})
}
