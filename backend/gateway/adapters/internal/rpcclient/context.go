// Package rpcclient contains transport helpers shared by Gateway's clients.
package rpcclient

import (
	"context"

	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"musicshop/gateway/core"
	"musicshop/internal/platform/fault"
	"musicshop/internal/platform/rpc"
)

func Context(ctx context.Context) context.Context {
	u := core.Actor(ctx)
	return rpc.WithPrincipal(ctx, rpc.Principal{ID: u.ID, Role: u.Role})
}
func Ping(ctx context.Context, conn *grpc.ClientConn) error {
	v, err := healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{})
	if err != nil {
		return err
	}
	if v.Status != healthpb.HealthCheckResponse_SERVING {
		return fault.New("unavailable", "service is not ready")
	}
	return nil
}
