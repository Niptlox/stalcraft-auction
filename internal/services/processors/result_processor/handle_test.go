package resultprocessor

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/Niptlox/stalcraft-auction/internal/services/auction"
	"github.com/Niptlox/stalcraft-auction/internal/services/auction/mocks"
	"github.com/stretchr/testify/require"
)

func TestHandle(t *testing.T) {
	ctx := context.Background()
	db := mocks.NewResultStorage(t)
	p := New(auction.NewResultService(db))
	sales := []models.HistoryRecord{{Time: time.Now(), Price: 100, Amount: 1}}
	db.EXPECT().SaveResult(ctx, "job", "missing", sales).Return(models.ErrNotFound)
	db.EXPECT().SaveResult(ctx, "job", "1k4q", sales).Return(nil)

	err := p.Handle(ctx, "job", []models.HistoryResult{{}, models.SuccessResult("missing", sales), models.SuccessResult("1k4q", sales)})

	require.NoError(t, err)
}

func TestStorageError(t *testing.T) {
	db := mocks.NewResultStorage(t)
	ctx := context.Background()
	wantErr := errors.New("storage unavailable")
	db.EXPECT().FailItem(ctx, "job", "1k4q").Return(wantErr)
	p := New(auction.NewResultService(db))

	err := p.Handle(ctx, "job", []models.HistoryResult{{ID: "1k4q", Error: "failed"}})

	require.ErrorIs(t, err, wantErr)
}

func TestEmptyHistoryIsSuccess(t *testing.T) {
	ctx := context.Background()
	db := mocks.NewResultStorage(t)
	db.EXPECT().SaveResult(ctx, "job", "1k4q", []models.HistoryRecord{}).Return(nil)
	p := New(auction.NewResultService(db))
	require.NoError(t, p.Handle(ctx, "job", []models.HistoryResult{models.SuccessResult("1k4q", nil)}))
}
