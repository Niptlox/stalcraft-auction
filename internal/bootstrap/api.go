package bootstrap

import (
	"context"

	"github.com/Niptlox/stalcraft-auction/config"
	"github.com/Niptlox/stalcraft-auction/internal/producer"
	"golang.org/x/sync/errgroup"
)

func RunAPI(ctx context.Context, cfg *config.Config) error {
	storage, err := InitPGStorage(ctx, cfg)
	if err != nil {
		return err
	}
	defer storage.Close()
	if err := prepareTopics(ctx, cfg); err != nil {
		return err
	}
	writer := producer.NewWriter(cfg.Kafka.Brokers, cfg.Kafka.HistoryTopic)
	defer writer.Close()
	service := InitAuctionService(storage, writer)
	handler := InitAuctionAPI(service)

	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() error { return RunServer(groupCtx, cfg, handler) })
	group.Go(func() error {
		return InitResultConsumer(storage).Consume(groupCtx, cfg.Kafka.Brokers, cfg.Kafka.ResultTopic, cfg.Kafka.ResultGroupID)
	})
	return group.Wait()
}
