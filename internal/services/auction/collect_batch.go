package auction

import (
	"context"
	"errors"
	"time"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/google/uuid"
)

func (s *Service) CollectBatch(ctx context.Context, tasks []models.HistoryRequest) (string, error) {
	if err := models.ValidateBatch(tasks); err != nil {
		return "", err
	}
	for _, task := range tasks {
		if _, err := s.storage.GetItemBySeed(ctx, task.ID); err != nil {
			return "", err
		}
	}
	requestID := uuid.NewString()
	if err := s.storage.CreateTasks(ctx, requestID, tasks); err != nil {
		return "", err
	}
	if err := s.publisher.Publish(ctx, requestID, tasks); err != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		return "", errors.Join(err, s.storage.FailTasks(cleanup, requestID))
	}
	return requestID, nil
}
