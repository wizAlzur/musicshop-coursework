package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"google.golang.org/grpc"

	"musicshop/internal/platform/rpc"
	"musicshop/ordering/adapters/catalog"
	"musicshop/ordering/adapters/db"
	grpcadapter "musicshop/ordering/adapters/grpc"
	"musicshop/ordering/adapters/payment"
	"musicshop/ordering/adapters/scheduler"
	"musicshop/ordering/config"
	"musicshop/ordering/core"
	pb "musicshop/proto/ordering/v1"
)

func main() {
	if err := run(); err != nil {
		slog.Error("ordering stopped", "error", err)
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
	catalogConn, err := rpc.Dial(cfg.CatalogAddress, "ordering", cfg.OrderingKey)
	if err != nil {
		return err
	}
	defer catalogConn.Close()
	paymentConn, err := rpc.Dial(cfg.PaymentAddress, "ordering", cfg.OrderingKey)
	if err != nil {
		return err
	}
	defer paymentConn.Close()
	service := core.NewService(store, catalog.New(catalogConn), payment.New(paymentConn))
	go scheduler.Run(ctx, service, cfg.PollInterval)
	return rpc.Serve(ctx, cfg.ListenAddress, map[string]string{"gateway": cfg.GatewayKey}, func(s *grpc.Server) { pb.RegisterOrderingServer(s, grpcadapter.New(service)) })
}
