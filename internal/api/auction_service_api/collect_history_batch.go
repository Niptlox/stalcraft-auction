package auction_service_api

import (
	"context"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	pb "github.com/Niptlox/stalcraft-auction/internal/pb/auction_api"
)

func (s *API) CollectHistoryBatch(ctx context.Context, req *pb.CollectHistoryBatchRequest) (*pb.CollectHistoryBatchResponse, error) {
	tasks := make([]models.HistoryRequest, 0, len(req.GetItems()))
	for _, item := range req.GetItems() {
		left, err := asTime(item.GetTimestampLeft())
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, models.HistoryRequest{ID: item.GetId(), Limit: item.GetLimit(), TimestampLeft: left})
	}
	id, err := s.service.CollectBatch(ctx, tasks)
	if err != nil {
		return nil, apiError(err)
	}
	return &pb.CollectHistoryBatchResponse{RequestId: id}, nil
}
