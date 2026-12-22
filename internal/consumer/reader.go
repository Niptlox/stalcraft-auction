package consumer

import (
	"context"

	"github.com/segmentio/kafka-go"
)

func Run(ctx context.Context, brokers []string, topic, groupID string, handle func(context.Context, kafka.Message) error) error {
	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: brokers, Topic: topic, GroupID: groupID,
		StartOffset: kafka.FirstOffset, CommitInterval: 0, MaxBytes: 16 * 1024 * 1024})
	return consume(ctx, reader, handle)
}

type messageReader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
	Close() error
}

func consume(ctx context.Context, reader messageReader, handle func(context.Context, kafka.Message) error) error {
	defer reader.Close()
	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			return err
		}
		if err := handle(ctx, msg); err != nil {
			return err
		}
		if err := reader.CommitMessages(ctx, msg); err != nil {
			return err
		}
	}
}

func RequestID(msg kafka.Message) string {
	for _, h := range msg.Headers {
		if h.Key == "request_id" {
			return string(h.Value)
		}
	}
	return string(msg.Key)
}
