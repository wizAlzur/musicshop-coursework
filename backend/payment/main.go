package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"google.golang.org/grpc"

	"musicshop/internal/platform/rpc"
	"musicshop/payment/adapters/db"
	grpcadapter "musicshop/payment/adapters/grpc"
	"musicshop/payment/adapters/yookassa"
	"musicshop/payment/config"
	"musicshop/payment/core"
	pb "musicshop/proto/payment/v1"
)

func main() {
	if err := run(); err != nil {
		slog.Error("payment stopped", "error", err)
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
	provider, err := yookassa.New(cfg.ProviderURL, cfg.ShopID, cfg.SecretKey)
	if err != nil {
		return err
	}
	service := core.NewService(store, provider, cfg.ReturnURL, cfg.RequireTest)
	return rpc.Serve(ctx, cfg.ListenAddress, map[string]string{"ordering": cfg.OrderingKey}, func(s *grpc.Server) { pb.RegisterPaymentsServer(s, grpcadapter.New(service)) })
}
