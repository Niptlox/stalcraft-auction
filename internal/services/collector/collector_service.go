package collector

import (
	"context"

	"github.com/Niptlox/stalcraft-auction/internal/models"
)

type Source interface {
	Page(context.Context, string, int) ([]models.HistoryRecord, error)
}

type ResultSender interface {
	Send(context.Context, string, models.HistoryResult) error
}

type Service struct {
	source  Source
	results ResultSender
}

func New(source Source, results ResultSender) *Service {
	return &Service{source: source, results: results}
}
