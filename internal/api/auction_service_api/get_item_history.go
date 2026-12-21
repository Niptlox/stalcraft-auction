package auction_service_api

import (
	"context"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	pb "github.com/Niptlox/stalcraft-auction/internal/pb/auction_api"
	pbmodels "github.com/Niptlox/stalcraft-auction/internal/pb/models"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *API) GetItemHistory(ctx context.Context, req *pb.GetItemHistoryRequest) (*pb.GetItemHistoryResponse, error) {
	left, err := asTime(req.GetTimestampLeft())
	if err != nil {
		return nil, err
	}
	right, err := asTime(req.GetTimestampRight())
	if err != nil {
		return nil, err
	}

	records, err := s.service.GetHistory(ctx, models.HistoryFilter{
		ItemID: req.GetItemId(), Limit: req.GetLimit(),
		Offset: req.GetOffset(), Left: left, Right: right,
	})
	if err != nil {
		return nil, apiError(err)
	}
	result := make([]*pbmodels.HistoryRecord, 0, len(records))
	for _, record := range records {
		result = append(result, &pbmodels.HistoryRecord{
			Time:  timestamppb.New(record.Time),
			Price: record.Price, Amount: record.Amount,
		})
	}
	return &pb.GetItemHistoryResponse{Records: result}, nil
}
