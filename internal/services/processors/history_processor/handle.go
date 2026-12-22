package historyprocessor

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Niptlox/stalcraft-auction/internal/models"
)

type Service interface {
	Process(context.Context, string, []models.HistoryRequest) error
}

type Processor struct{ service Service }

func New(service Service) *Processor { return &Processor{service: service} }

func (p *Processor) Handle(ctx context.Context, id string, tasks []models.HistoryRequest) error {
	err := p.service.Process(ctx, id, tasks)
	if errors.Is(err, models.ErrInvalid) {
		slog.Warn("invalid request batch", "error", err)
		return nil
	}
	return err
}
