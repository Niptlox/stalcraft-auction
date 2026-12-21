package auction

import (
	"context"
	"github.com/Niptlox/stalcraft-auction/internal/models"
)

func (s *Service) GetItems(ctx context.Context) ([]models.Item, error) {
	return s.storage.GetItems(ctx)
}
