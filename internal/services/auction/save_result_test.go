package auction

import (
	"time"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/Niptlox/stalcraft-auction/internal/services/auction/mocks"
)

func (s *AuctionServiceSuite) TestSaveResult() {
	storage := mocks.NewResultStorage(s.T())
	sales := []models.HistoryRecord{{Time: time.Now(), Price: 100, Amount: 1}}
	storage.EXPECT().SaveResult(s.ctx, "job", "1k4q", sales).Return(nil)

	err := NewResultService(storage).Save(s.ctx, "job", "1k4q", sales)

	s.NoError(err)
}

func (s *AuctionServiceSuite) TestInvalidSale() {
	storage := mocks.NewResultStorage(s.T())
	storage.EXPECT().FailItem(s.ctx, "job", "1k4q").Return(nil)

	err := NewResultService(storage).Save(s.ctx, "job", "1k4q", []models.HistoryRecord{{Price: -1}})

	s.NoError(err)
}
