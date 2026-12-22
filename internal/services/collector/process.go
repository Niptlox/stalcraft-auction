package collector

import (
	"context"
	"log/slog"

	"github.com/Niptlox/stalcraft-auction/internal/models"
)

func (s *Service) Process(ctx context.Context, requestID string, tasks []models.HistoryRequest) error {
	if err := models.ValidateBatch(tasks); err != nil {
		return err
	}
	for _, task := range tasks {
		records, err := s.Download(ctx, task)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			slog.Error("download item", "request_id", requestID, "id", task.ID, "error", err)
			if err := s.results.Send(ctx, requestID, models.HistoryResult{ID: task.ID,
				Error: "history collection failed; check collector logs"}); err != nil {
				return err
			}
			continue
		}
		if err := s.results.Send(ctx, requestID, models.SuccessResult(task.ID, records)); err != nil {
			return err
		}
	}
	return nil
}
