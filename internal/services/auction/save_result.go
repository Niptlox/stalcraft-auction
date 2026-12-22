package auction

import (
	"context"

	"github.com/Niptlox/stalcraft-auction/internal/models"
)

type ResultStorage interface {
	SaveResult(context.Context, string, string, []models.HistoryRecord) error
	FailItem(context.Context, string, string) error
}

type ResultService struct{ storage ResultStorage }

func NewResultService(storage ResultStorage) *ResultService { return &ResultService{storage: storage} }

func (s *ResultService) Save(ctx context.Context, id, seed string, rows []models.HistoryRecord) error {
	for _, r := range rows {
		if r.Time.IsZero() || r.Price < 0 || r.Amount <= 0 {
			return s.Fail(ctx, id, seed)
		}
	}
	return s.storage.SaveResult(ctx, id, seed, rows)
}

func (s *ResultService) Fail(ctx context.Context, id, seed string) error {
	return s.storage.FailItem(ctx, id, seed)
}
