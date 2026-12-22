package auction

import (
	"context"

	"github.com/Niptlox/stalcraft-auction/internal/models"
)

type Storage interface {
	CreateTasks(context.Context, string, []models.HistoryRequest) error
	FailTasks(context.Context, string) error
	GetStatus(context.Context, string) ([]models.CollectionItem, error)
	GetItems(context.Context) ([]models.Item, error)
	GetItem(context.Context, int64) (models.Item, error)
	GetHistory(context.Context, models.HistoryFilter) ([]models.HistoryRecord, error)
	GetItemBySeed(context.Context, string) (models.Item, error)
}

type CatalogCache interface {
	Get(context.Context) ([]models.Item, bool)
	Set(context.Context, []models.Item)
}

type Publisher interface {
	Publish(context.Context, string, []models.HistoryRequest) error
}

type Service struct {
	storage   Storage
	cache     CatalogCache
	publisher Publisher
}

func New(storage Storage, cache CatalogCache, publisher Publisher) *Service {
	return &Service{storage: storage, cache: cache, publisher: publisher}
}
