package auction

import (
	"context"
	"github.com/Niptlox/stalcraft-auction/internal/models"
)

type Storage interface {
	GetItems(context.Context) ([]models.Item, error)
	GetItem(context.Context, int64) (models.Item, error)
	GetHistory(context.Context, models.HistoryFilter) ([]models.HistoryRecord, error)
}
type Service struct{ storage Storage }

func New(storage Storage) *Service { return &Service{storage: storage} }
