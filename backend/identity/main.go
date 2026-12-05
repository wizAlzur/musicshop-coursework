package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"google.golang.org/grpc"

	"musicshop/identity/adapters/db"
	grpcadapter "musicshop/identity/adapters/grpc"
	"musicshop/identity/adapters/password"
	"musicshop/identity/config"
	"musicshop/identity/core"
	"musicshop/internal/platform/rpc"
	pb "musicshop/proto/identity/v1"
)

func main() {
	if err := run(); err != nil {
		slog.Error("identity stopped", "error", err)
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
	passwords, err := password.New()
	if err != nil {
		return err
	}
	service := core.NewService(store, passwords, cfg.SessionTTL)
	if email := cfg.BootstrapEmail; email != "" {
		if err = service.BootstrapEmployee(init, email, cfg.BootstrapPassword); err != nil {
			return err
		}
	}
	return rpc.Serve(ctx, cfg.ListenAddress, map[string]string{"gateway": cfg.GatewayKey}, func(s *grpc.Server) { pb.RegisterIdentityServer(s, grpcadapter.New(service)) })
}
