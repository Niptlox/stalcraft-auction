package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Niptlox/stalcraft-auction/config"
	"github.com/Niptlox/stalcraft-auction/internal/bootstrap"
	"github.com/joho/godotenv"
)

func run(ctx context.Context, path string, start func(context.Context, *config.Config) error) error {
	if path == "" {
		path = "config.collector.yaml"
	}
	cfg, err := config.LoadConfig(path)
	if err != nil {
		return err
	}
	err = start(ctx, cfg)
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Getenv("CONFIG_PATH"), bootstrap.RunCollector); err != nil {
		log.Fatal(err)
	}
}
