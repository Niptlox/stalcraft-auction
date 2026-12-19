package collector

import (
	"context"

	"github.com/Niptlox/stalcraft-auction/internal/models"
)

type Source interface {
	Page(context.Context, string, int) ([]models.HistoryRecord, error)
}

type Service struct{ source Source }

func New(source Source) *Service { return &Service{source: source} }
