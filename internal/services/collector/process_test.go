package collector

import (
	"errors"
	"time"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	"github.com/stretchr/testify/mock"
)

func (s *CollectorSuite) TestProcessSuccess() {
	tasks := []models.HistoryRequest{{ID: "1k4q", Limit: 1}}
	sales := []models.HistoryRecord{{Time: time.Now(), Price: 100, Amount: 1}}
	s.source.EXPECT().Page(s.ctx, "1k4q", 0).Return(sales, nil)
	s.sender.EXPECT().Send(s.ctx, "job", models.SuccessResult("1k4q", sales)).Return(nil)

	err := s.service.Process(s.ctx, "job", tasks)

	s.NoError(err)
}

func (s *CollectorSuite) TestProcessSourceFailure() {
	tasks := []models.HistoryRequest{{ID: "1k4q", Limit: 1}}
	s.source.EXPECT().Page(s.ctx, "1k4q", 0).Return(nil, errors.New("unavailable"))
	s.sender.EXPECT().Send(s.ctx, "job", mock.MatchedBy(func(r models.HistoryResult) bool { return r.ID == "1k4q" && r.Error != "" })).Return(nil)

	err := s.service.Process(s.ctx, "job", tasks)

	s.NoError(err)
}

func (s *CollectorSuite) TestProcessEmptyBatch() {
	s.ErrorIs(s.service.Process(s.ctx, "job", nil), models.ErrInvalid)
}

func (s *CollectorSuite) TestPublishFailure() {
	tasks := []models.HistoryRequest{{ID: "1k4q", Limit: 1}}
	wantErr := errors.New("publish failed")
	s.source.EXPECT().Page(s.ctx, "1k4q", 0).Return(nil, nil)
	s.sender.EXPECT().Send(s.ctx, "job", mock.Anything).Return(wantErr)

	err := s.service.Process(s.ctx, "job", tasks)

	s.ErrorIs(err, wantErr)
}
