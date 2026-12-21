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
)

func run(ctx context.Context, path string, start func(context.Context, *config.Config) error) error {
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, config.Path(), bootstrap.RunAPI); err != nil {
		log.Fatal(err)
	}
}
