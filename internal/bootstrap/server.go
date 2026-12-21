package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/Niptlox/stalcraft-auction/config"
	pb "github.com/Niptlox/stalcraft-auction/internal/pb/auction_api"
	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func RunServer(ctx context.Context, cfg *config.Config, api pb.AuctionServiceServer) error {
	listener, err := net.Listen("tcp", cfg.API.GRPCAddr)
	if err != nil {
		return err
	}
	defer listener.Close()
	server := grpc.NewServer()
	pb.RegisterAuctionServiceServer(server, api)

	conn, err := grpc.NewClient(cfg.API.GRPCTarget,
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()
	gateway := runtime.NewServeMux()
	if err := pb.RegisterAuctionServiceHandler(ctx, gateway, conn); err != nil {
		return err
	}

	mux := chi.NewRouter()
	mux.Mount("/", gateway)
	mux.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, cfg.API.SwaggerPath)
	})
	mux.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))
	httpServer := &http.Server{
		Addr:              cfg.API.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() error {
		slog.Info("gRPC server", "addr", cfg.API.GRPCAddr)
		err := server.Serve(listener)
		if errors.Is(err, grpc.ErrServerStopped) {
			return nil
		}
		return err
	})
	group.Go(func() error {
		slog.Info("HTTP server", "addr", cfg.API.HTTPAddr)
		err := httpServer.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	})
	group.Go(func() error {
		<-groupCtx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			_ = httpServer.Close()
		}
		done := make(chan struct{})
		go func() {
			server.GracefulStop()
			close(done)
		}()
		select {
		case <-done:
		case <-shutdownCtx.Done():
			server.Stop()
			<-done
		}
		return nil
	})
	return group.Wait()
}
