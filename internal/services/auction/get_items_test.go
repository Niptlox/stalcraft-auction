package auction

import (
	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/Niptlox/stalcraft-auction/internal/services/auction/mocks"
	"github.com/google/uuid"
)

func (s *AuctionServiceSuite) TestCatalogCache() {
	cache := mocks.NewCatalogCache(s.T())
	service := New(s.storage, cache, nil)
	items := []models.Item{{ID: 1, Seed: "1k4q", Name: "Сало"}}
	cache.EXPECT().Get(s.ctx).Return(nil, false).Once()
	s.storage.EXPECT().GetItems(s.ctx).Return(items, nil).Once()
	cache.EXPECT().Set(s.ctx, items).Once()
	cache.EXPECT().Get(s.ctx).Return(items, true).Once()

	for range 2 {
		got, err := service.GetItems(s.ctx)
		s.Require().NoError(err)
		s.Equal(items, got)
	}
}

func (s *AuctionServiceSuite) TestStatus() {
	id := uuid.NewString()
	items := []models.CollectionItem{{ID: "1k4q", Status: "completed"}}
	s.storage.EXPECT().GetStatus(s.ctx, id).Return(items, nil)

	got, err := s.service.GetStatus(s.ctx, id)

	s.Require().NoError(err)
	s.Equal(items, got)
}

func (s *AuctionServiceSuite) TestInvalidRequestID() {
	_, err := s.service.GetStatus(s.ctx, "invalid")
	s.ErrorIs(err, models.ErrInvalid)
}
