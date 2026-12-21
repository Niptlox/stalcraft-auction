package auction_service_api

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Niptlox/stalcraft-auction/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func apiError(err error) error {
	switch {
	case errors.Is(err, models.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, models.ErrNotFound):
		return status.Error(codes.NotFound, "not found")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	default:
		slog.Error("api error", "error", err)
		return status.Error(codes.Internal, "internal error")
	}
}
