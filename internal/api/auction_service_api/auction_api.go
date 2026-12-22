package auction_service_api

import (
	"context"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	pb "github.com/Niptlox/stalcraft-auction/internal/pb/auction_api"
)

type AuctionService interface {
	GetStatus(context.Context, string) ([]models.CollectionItem, error)
	GetItems(context.Context) ([]models.Item, error)
	GetHistory(context.Context, models.HistoryFilter) ([]models.HistoryRecord, error)
	CollectBatch(context.Context, []models.HistoryRequest) (string, error)
}

type API struct {
	pb.UnimplementedAuctionServiceServer
	service AuctionService
}

func New(service AuctionService) *API {
	return &API{service: service}
}
