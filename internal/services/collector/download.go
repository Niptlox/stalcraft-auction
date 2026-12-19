package collector

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/Niptlox/stalcraft-auction/internal/stalcraft"
)

func (s *Service) Download(ctx context.Context, task models.HistoryRequest) ([]models.HistoryRecord, error) {
	if task.Limit < 0 || task.Limit > models.MaxRows ||
		(task.Limit > 0) == (task.TimestampLeft != nil) {
		return nil, fmt.Errorf("invalid collection mode")
	}
	records := make([]models.HistoryRecord, 0)
	for offset := 0; ; offset += stalcraft.PageSize {
		page, err := s.source.Page(ctx, task.ID, offset)
		if err != nil {
			return nil, err
		}
		stop := false
		for _, record := range page {
			if task.TimestampLeft != nil && record.Time.Before(*task.TimestampLeft) {
				stop = true
				continue
			}
			records = append(records, record)
			if len(records) > models.MaxRows {
				return nil, fmt.Errorf("snapshot exceeds %d rows", models.MaxRows)
			}
			if task.Limit > 0 && len(records) >= int(task.Limit) {
				return records, nil
			}
		}
		slog.Info("download page", "seed", task.ID, "offset", offset, "rows", len(records))
		if stop || len(page) < stalcraft.PageSize {
			return records, nil
		}
	}
}
