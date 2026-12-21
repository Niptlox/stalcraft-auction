package bootstrap

import (
	"context"
	"github.com/Niptlox/stalcraft-auction/config"
	pb "github.com/Niptlox/stalcraft-auction/internal/pb/auction_api"
	"google.golang.org/grpc"
	"log/slog"
	"net"
)

func RunServer(ctx context.Context, cfg *config.Config, api pb.AuctionServiceServer) error {
	listener, err := net.Listen("tcp", cfg.API.GRPCAddr)
	if err != nil {
		return err
	}
	defer listener.Close()
	server := grpc.NewServer()
	pb.RegisterAuctionServiceServer(server, api)
	go func() { <-ctx.Done(); server.GracefulStop() }()
	slog.Info("gRPC server", "addr", listener.Addr())
	return server.Serve(listener)
}
