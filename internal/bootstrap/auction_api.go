package bootstrap

import (
	api "github.com/Niptlox/stalcraft-auction/internal/api/auction_service_api"
)

func InitAuctionAPI(service api.AuctionService) *api.API { return api.New(service) }
