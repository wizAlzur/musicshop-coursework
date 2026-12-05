package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"google.golang.org/grpc"

	"musicshop/catalog/adapters/db"
	grpcadapter "musicshop/catalog/adapters/grpc"
	"musicshop/catalog/config"
	"musicshop/catalog/core"
	"musicshop/internal/platform/rpc"
	pb "musicshop/proto/catalog/v1"
)

func main() {
	if err := run(); err != nil {
		slog.Error("catalog stopped", "error", err)
		os.Exit(1)
	}
}
func run() error {
	cfg := config.MustLoad()
	ctx, stop := rpc.Context()
	defer stop()
	init, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	store, err := db.New(init, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer store.Close()
	service := core.NewService(store)
	return rpc.Serve(ctx, cfg.ListenAddress, map[string]string{"gateway": cfg.GatewayKey, "ordering": cfg.OrderingKey}, func(s *grpc.Server) { pb.RegisterCatalogServer(s, grpcadapter.New(service)) })
}
