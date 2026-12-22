package auction

import (
	"context"
	"fmt"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/google/uuid"
)

func (s *Service) GetStatus(ctx context.Context, id string) ([]models.CollectionItem, error) {
	u, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid request_id", models.ErrInvalid)
	}
	return s.storage.GetStatus(ctx, u.String())
}
