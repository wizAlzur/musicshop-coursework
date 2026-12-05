package main

import (
	"context"
	"crypto/tls"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"musicshop/gateway/adapters/catalog"
	"musicshop/gateway/adapters/identity"
	"musicshop/gateway/adapters/ordering"
	"musicshop/gateway/adapters/rest"
	"musicshop/gateway/adapters/web"
	"musicshop/gateway/config"
	"musicshop/gateway/core"
	"musicshop/internal/platform/rpc"
)

func main() {
	if err := run(); err != nil {
		slog.Error("gateway stopped", "error", err)
		os.Exit(1)
	}
}
func run() error {
	cfg := config.MustLoad()
	ctx, stop := rpc.Context()
	defer stop()
	identityConn, err := rpc.Dial(cfg.IdentityAddress, "gateway", cfg.GatewayKey)
	if err != nil {
		return err
	}
	defer identityConn.Close()
	catalogConn, err := rpc.Dial(cfg.CatalogAddress, "gateway", cfg.GatewayKey)
	if err != nil {
		return err
	}
	defer catalogConn.Close()
	orderingConn, err := rpc.Dial(cfg.OrderingAddress, "gateway", cfg.GatewayKey)
	if err != nil {
		return err
	}
	defer orderingConn.Close()

	identityClient := identity.New(identityConn)
	catalogClient := catalog.New(catalogConn)
	orderingClient := ordering.New(orderingConn)
	handler := rest.New(identityClient, catalogClient, orderingClient, []core.Pinger{identityClient, catalogClient, orderingClient}).Handler()
	if cfg.WebRoot != "" {
		handler, err = web.Handler(handler, cfg.WebRoot)
		if err != nil {
			return err
		}
	}
	srv := &http.Server{
		Addr: cfg.ListenAddress, Handler: handler,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
		TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}
	go func() {
		<-ctx.Done()
		clean, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = srv.Shutdown(clean)
	}()
	slog.Info("HTTPS gateway ready", "address", srv.Addr)
	err = srv.ListenAndServeTLS(cfg.TLSCertFile, cfg.TLSKeyFile)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
