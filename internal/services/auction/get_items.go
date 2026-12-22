package auction

import (
	"context"

	"github.com/Niptlox/stalcraft-auction/internal/models"
)

func (s *Service) GetItems(ctx context.Context) ([]models.Item, error) {
	if s.cache != nil {
		if items, ok := s.cache.Get(ctx); ok {
			return items, nil
		}
	}
	items, err := s.storage.GetItems(ctx)
	if err == nil && s.cache != nil {
		s.cache.Set(ctx, items)
	}
	return items, err
}
