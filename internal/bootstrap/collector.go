package bootstrap

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/Niptlox/stalcraft-auction/config"
	"github.com/Niptlox/stalcraft-auction/internal/producer"
	"github.com/Niptlox/stalcraft-auction/internal/services/collector"
	"github.com/Niptlox/stalcraft-auction/internal/stalcraft"
	"github.com/Niptlox/stalcraft-auction/internal/storage/redisstorage"
	"github.com/redis/go-redis/v9"
)

func RunCollector(ctx context.Context, cfg *config.Config) error {
	clientID := os.Getenv("CLIENT_ID")
	clientSecret := os.Getenv("CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		return fmt.Errorf("CLIENT_ID and CLIENT_SECRET are required")
	}
	if cfg.Stalcraft.Region != "RU" {
		return fmt.Errorf("this database is configured for RU only")
	}

	redisClient := redis.NewClient(&redis.Options{Addr: cfg.Redis.Addr, DB: cfg.Redis.DB})
	defer redisClient.Close()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("ping redis: %w", err)
	}

	limiter, err := redisstorage.New(redisClient,
		cfg.Redis.RateKey, cfg.Stalcraft.RequestsPerMinute)
	if err != nil {
		return err
	}

	httpClient := &http.Client{Timeout: 30 * time.Second}
	defer httpClient.CloseIdleConnections()
	tokens := stalcraft.NewTokenManager(clientID, clientSecret,
		"https://exbo.net/oauth/token", httpClient)
	source := stalcraft.NewClient("https://eapi.stalcraft.net",
		cfg.Stalcraft.Region, httpClient, tokens, limiter)

	if err := PrepareTopics(ctx, cfg); err != nil {
		return err
	}
	resultWriter := producer.NewWriter(cfg.Kafka.Brokers, cfg.Kafka.ResultTopic)
	defer resultWriter.Close()
	service := collector.New(source, producer.NewResultSender(resultWriter))
	return InitHistoryConsumer(service).Consume(ctx, cfg.Kafka.Brokers, cfg.Kafka.HistoryTopic, cfg.Kafka.GroupID)
}
