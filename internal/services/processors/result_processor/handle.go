package resultprocessor

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Niptlox/stalcraft-auction/internal/models"
)

type Service interface {
	Fail(context.Context, string, string) error
	Save(context.Context, string, string, []models.HistoryRecord) error
}

type Processor struct{ service Service }

func New(service Service) *Processor { return &Processor{service: service} }

func (p *Processor) Handle(ctx context.Context, id string, results []models.HistoryResult) error {
	for _, r := range results {
		if r.ID == "" {
			slog.Warn("missing seed", "request_id", id)
			continue
		}
		var err error
		if r.Error != "" || r.History == nil || len(*r.History) > models.MaxRows {
			err = p.service.Fail(ctx, id, r.ID)
		} else {
			rows := make([]models.HistoryRecord, 0, len(*r.History))
			for _, sale := range *r.History {
				rows = append(rows, models.HistoryRecord{Time: sale.Timestamp, Price: sale.Price, Amount: sale.Amount})
			}
			err = p.service.Save(ctx, id, r.ID, rows)
		}
		if errors.Is(err, models.ErrNotFound) {
			slog.Warn("unknown item", "id", r.ID)
			continue
		}
		if err != nil {
			return err
		}
		slog.Info("result processed", "request_id", id, "id", r.ID)
	}
	return nil
}
