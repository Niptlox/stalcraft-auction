package bootstrap

import (
	"context"
	"github.com/Niptlox/stalcraft-auction/config"
	"github.com/Niptlox/stalcraft-auction/internal/services/auction"
)

func RunAPI(ctx context.Context, cfg *config.Config) error {
	db, err := InitPGStorage(ctx, cfg)
	if err != nil {
		return err
	}
	defer db.Close()
	return RunServer(ctx, cfg, InitAuctionAPI(auction.New(db)))
}
