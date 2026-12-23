package historyprocessor

import (
	"context"
	"testing"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/Niptlox/stalcraft-auction/internal/services/collector"
	"github.com/Niptlox/stalcraft-auction/internal/services/collector/mocks"
	"github.com/stretchr/testify/require"
)

func TestHandle(t *testing.T) {
	ctx := context.Background()
	source := mocks.NewSource(t)
	sender := mocks.NewResultSender(t)
	p := New(collector.New(source, sender))
	source.EXPECT().Page(ctx, "1k4q", 0).Return(nil, nil)
	sender.EXPECT().Send(ctx, "job", models.SuccessResult("1k4q", nil)).Return(nil)

	require.NoError(t, p.Handle(ctx, "job", nil))
	require.NoError(t, p.Handle(ctx, "job", []models.HistoryRequest{{ID: "1k4q", Limit: 1}}))
}
