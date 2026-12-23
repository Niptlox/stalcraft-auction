package auction

import (
	"context"
	"testing"
	"time"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/Niptlox/stalcraft-auction/internal/services/auction/mocks"
	"github.com/stretchr/testify/suite"
)

type AuctionServiceSuite struct {
	suite.Suite
	ctx       context.Context
	storage   *mocks.Storage
	publisher *mocks.Publisher
	service   *Service
}

func (s *AuctionServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.storage = mocks.NewStorage(s.T())
	s.publisher = mocks.NewPublisher(s.T())
	s.service = New(s.storage, nil, s.publisher)
}

func (s *AuctionServiceSuite) TestGetHistorySuccess() {
	filter := models.HistoryFilter{ItemID: 1, Limit: 5}
	sales := []models.HistoryRecord{{Time: time.Now(), Price: 100, Amount: 1}}
	s.storage.EXPECT().GetItem(s.ctx, filter.ItemID).Return(models.Item{ID: 1}, nil)
	s.storage.EXPECT().GetHistory(s.ctx, filter).Return(sales, nil)

	got, err := s.service.GetHistory(s.ctx, filter)

	s.Require().NoError(err)
	s.Equal(sales, got)
}

func (s *AuctionServiceSuite) TestGetHistoryStorageError() {
	filter := models.HistoryFilter{ItemID: 1}
	s.storage.EXPECT().GetItem(s.ctx, filter.ItemID).Return(models.Item{}, models.ErrNotFound)

	_, err := s.service.GetHistory(s.ctx, filter)

	s.ErrorIs(err, models.ErrNotFound)
}

func (s *AuctionServiceSuite) TestGetHistoryInvalidLimit() {
	_, err := s.service.GetHistory(s.ctx, models.HistoryFilter{ItemID: 1, Limit: -1})
	s.ErrorIs(err, models.ErrInvalid)
}

func TestAuctionService(t *testing.T) { suite.Run(t, new(AuctionServiceSuite)) }
