package bootstrap

import (
	"context"

	"github.com/Niptlox/stalcraft-auction/config"
	"github.com/Niptlox/stalcraft-auction/internal/producer"
	"github.com/Niptlox/stalcraft-auction/internal/storage/redisstorage"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/errgroup"
)

func RunAPI(ctx context.Context, cfg *config.Config) error {
	storage, err := InitPGStorage(ctx, cfg)
	if err != nil {
		return err
	}
	defer storage.Close()
	redisClient := redis.NewClient(&redis.Options{Addr: cfg.Redis.Addr, DB: cfg.Redis.DB})
	defer redisClient.Close()
	cache := redisstorage.NewCatalogCache(redisClient)
	cache.Invalidate(ctx)
	if err := prepareTopics(ctx, cfg); err != nil {
		return err
	}
	writer := producer.NewWriter(cfg.Kafka.Brokers, cfg.Kafka.HistoryTopic)
	defer writer.Close()
	service := InitAuctionService(storage, cache, writer)
	handler := InitAuctionAPI(service)

	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() error { return RunServer(groupCtx, cfg, handler) })
	group.Go(func() error {
		return InitResultConsumer(storage).Consume(groupCtx, cfg.Kafka.Brokers, cfg.Kafka.ResultTopic, cfg.Kafka.ResultGroupID)
	})
	return group.Wait()
}
