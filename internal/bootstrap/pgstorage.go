package bootstrap

import (
	"context"
	"fmt"

	"github.com/Niptlox/stalcraft-auction/config"
	"github.com/Niptlox/stalcraft-auction/internal/storage/pgstorage"
)

func InitPGStorage(ctx context.Context, cfg *config.Config) (*pgstorage.PGStorage, error) {
	if cfg.Database.DSN == "" {
		return nil, fmt.Errorf("database DSN is required for auction-api")
	}
	storage, err := pgstorage.New(ctx, cfg.Database.DSN)
	if err != nil {
		return nil, err
	}

	if err := storage.ImportItems(ctx, cfg.API.ItemsPath); err != nil {
		storage.Close()
		return nil, fmt.Errorf("import catalog: %w", err)
	}

	return storage, nil
}
