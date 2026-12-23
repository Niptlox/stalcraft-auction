package collector

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/Niptlox/stalcraft-auction/internal/services/collector/mocks"
	"github.com/Niptlox/stalcraft-auction/internal/stalcraft"
	"github.com/stretchr/testify/suite"
)

type CollectorSuite struct {
	suite.Suite
	ctx     context.Context
	source  *mocks.Source
	sender  *mocks.ResultSender
	service *Service
}

func (s *CollectorSuite) SetupTest() {
	s.ctx = context.Background()
	s.source = mocks.NewSource(s.T())
	s.sender = mocks.NewResultSender(s.T())
	s.service = New(s.source, s.sender)
}

func (s *CollectorSuite) TestDownloadSuccess() {
	task := models.HistoryRequest{ID: "1k4q", Limit: 1}
	sales := []models.HistoryRecord{{Time: time.Now(), Price: 100, Amount: 1}}
	s.source.EXPECT().Page(s.ctx, task.ID, 0).Return(sales, nil)

	got, err := s.service.Download(s.ctx, task)

	s.Require().NoError(err)
	s.Equal(sales, got)
}

func (s *CollectorSuite) TestDownloadSourceError() {
	task := models.HistoryRequest{ID: "1k4q", Limit: 1}
	wantErr := errors.New("source unavailable")
	s.source.EXPECT().Page(s.ctx, task.ID, 0).Return(nil, wantErr)

	_, err := s.service.Download(s.ctx, task)

	s.ErrorIs(err, wantErr)
}

func (s *CollectorSuite) TestDownloadInvalidLimit() {
	_, err := s.service.Download(s.ctx, models.HistoryRequest{ID: "1k4q", Limit: -1})
	s.Error(err)
}

func TestCollector(t *testing.T) { suite.Run(t, new(CollectorSuite)) }

func (s *CollectorSuite) TestDownloadSince() {
	at := time.Now().Add(-time.Hour)
	sales := []models.HistoryRecord{{Time: at}, {Time: at.Add(-time.Minute)}}
	s.source.EXPECT().Page(s.ctx, "1k4q", 0).Return(sales, nil)

	got, err := s.service.Download(s.ctx, models.HistoryRequest{ID: "1k4q", TimestampLeft: &at})

	s.Require().NoError(err)
	s.Equal(sales[:1], got)
}

func (s *CollectorSuite) TestDownloadSecondPage() {
	const size = stalcraft.PageSize
	first := make([]models.HistoryRecord, size)
	last := models.HistoryRecord{Time: time.Now(), Price: 120, Amount: 1}
	s.source.EXPECT().Page(s.ctx, "1k4q", 0).Return(first, nil).Once()
	s.source.EXPECT().Page(s.ctx, "1k4q", size).Return([]models.HistoryRecord{last, {}}, nil).Once()

	got, err := s.service.Download(s.ctx, models.HistoryRequest{ID: "1k4q", Limit: size + 1})

	s.Require().NoError(err)
	s.Require().Len(got, size+1)
	s.Equal(last, got[size])
}
