package auction_service_api

import (
	"context"

	pb "github.com/Niptlox/stalcraft-auction/internal/pb/auction_api"
)

func (s *API) GetCollectionStatus(ctx context.Context, req *pb.GetCollectionStatusRequest) (*pb.GetCollectionStatusResponse, error) {
	items, err := s.service.GetStatus(ctx, req.GetRequestId())
	if err != nil {
		return nil, apiError(err)
	}
	out := &pb.GetCollectionStatusResponse{RequestId: req.GetRequestId()}
	for _, v := range items {
		out.Items = append(out.Items, &pb.CollectionItem{Id: v.ID, Status: v.Status, Received: v.Received, Error: v.Error})
	}
	return out, nil
}
