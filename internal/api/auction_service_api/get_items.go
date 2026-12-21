package auction_service_api

import (
	"context"

	pb "github.com/Niptlox/stalcraft-auction/internal/pb/auction_api"
	pbmodels "github.com/Niptlox/stalcraft-auction/internal/pb/models"
)

func (s *API) GetItems(ctx context.Context, req *pb.GetItemsRequest) (*pb.GetItemsResponse, error) {
	items, err := s.service.GetItems(ctx)
	if err != nil {
		return nil, apiError(err)
	}
	result := make([]*pbmodels.Item, 0, len(items))
	for _, item := range items {
		result = append(result, &pbmodels.Item{
			Id: item.ID, Seed: item.Seed, Name: item.Name,
		})
	}
	return &pb.GetItemsResponse{Items: result}, nil
}
