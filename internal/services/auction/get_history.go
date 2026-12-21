package auction

import (
	"context"
	"fmt"

	"github.com/Niptlox/stalcraft-auction/internal/models"
)

func (s *Service) GetHistory(ctx context.Context, f models.HistoryFilter) ([]models.HistoryRecord, error) {
	if f.ItemID <= 0 || f.Limit < 0 || f.Limit > 2000 || f.Offset < 0 {
		return nil, fmt.Errorf("%w: invalid item_id, limit or offset", models.ErrInvalid)
	}
	if f.Left != nil && f.Right != nil && f.Left.After(*f.Right) {
		return nil, fmt.Errorf("%w: left timestamp is after right", models.ErrInvalid)
	}
	if f.Limit == 0 {
		f.Limit = 400
	}
	if _, err := s.storage.GetItem(ctx, f.ItemID); err != nil {
		return nil, err
	}
	return s.storage.GetHistory(ctx, f)
}
