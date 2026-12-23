package auction

import (
	"context"
	"errors"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/stretchr/testify/mock"
)

func (s *AuctionServiceSuite) TestCollectSuccess() {
	tasks := []models.HistoryRequest{{ID: "1k4q", Limit: 5}}
	s.storage.EXPECT().GetItemBySeed(s.ctx, "1k4q").Return(models.Item{ID: 1}, nil)
	var storedID string
	s.storage.EXPECT().CreateTasks(s.ctx, mock.Anything, tasks).Run(func(_ context.Context, id string, _ []models.HistoryRequest) {
		storedID = id
	}).Return(nil).Once()
	s.publisher.EXPECT().Publish(s.ctx, mock.MatchedBy(func(id string) bool { return id != "" && id == storedID }), tasks).Return(nil)

	id, err := s.service.CollectBatch(s.ctx, tasks)

	s.Require().NoError(err)
	s.NotEmpty(id)
	s.Equal(storedID, id)
}

func (s *AuctionServiceSuite) TestCollectPublishError() {
	tasks := []models.HistoryRequest{{ID: "1k4q", Limit: 5}}
	wantErr := errors.New("broker unavailable")
	s.storage.EXPECT().GetItemBySeed(s.ctx, "1k4q").Return(models.Item{ID: 1}, nil)
	var storedID string
	s.storage.EXPECT().CreateTasks(s.ctx, mock.Anything, tasks).Run(func(_ context.Context, id string, _ []models.HistoryRequest) {
		storedID = id
	}).Return(nil).Once()
	s.publisher.EXPECT().Publish(s.ctx, mock.MatchedBy(func(id string) bool { return id != "" && id == storedID }), tasks).Return(wantErr)
	s.storage.EXPECT().FailTasks(mock.Anything, mock.MatchedBy(func(id string) bool { return id == storedID })).Return(nil)

	_, err := s.service.CollectBatch(s.ctx, tasks)

	s.ErrorIs(err, wantErr)
}

func (s *AuctionServiceSuite) TestEmptyBatch() {
	_, err := s.service.CollectBatch(s.ctx, nil)
	s.ErrorIs(err, models.ErrInvalid)
}

func (s *AuctionServiceSuite) TestUnknownItem() {
	tasks := []models.HistoryRequest{{ID: "missing", Limit: 1}}
	s.storage.EXPECT().GetItemBySeed(s.ctx, "missing").Return(models.Item{}, models.ErrNotFound)

	_, err := s.service.CollectBatch(s.ctx, tasks)

	s.ErrorIs(err, models.ErrNotFound)
}
