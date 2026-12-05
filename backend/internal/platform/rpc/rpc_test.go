package rpc

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestServiceCredentialBoundary(t *testing.T) {
	intercept := interceptor(map[string]string{"gateway": "gateway-secret", "ordering": "ordering-secret"})
	info := &grpc.UnaryServerInfo{FullMethod: "/shop.v1.Catalog/CreateProduct"}
	for _, v := range []struct {
		name string
		md   metadata.MD
		code codes.Code
	}{
		{"missing", metadata.MD{}, codes.Unauthenticated},
		{"forged actor", metadata.Pairs("x-shop-caller", "gateway", "x-shop-key", "wrong", "x-shop-role", "employee"), codes.Unauthenticated},
		{"duplicate key", metadata.Pairs("x-shop-caller", "gateway", "x-shop-key", "gateway-secret", "x-shop-key", "wrong"), codes.Unauthenticated},
		{"wrong caller", metadata.Pairs("x-shop-caller", "ordering", "x-shop-key", "ordering-secret", "x-shop-user-id", "u", "x-shop-role", "employee"), codes.PermissionDenied},
		{"customer", metadata.Pairs("x-shop-caller", "gateway", "x-shop-key", "gateway-secret", "x-shop-user-id", "u", "x-shop-role", "customer"), codes.PermissionDenied},
		{"employee", metadata.Pairs("x-shop-caller", "gateway", "x-shop-key", "gateway-secret", "x-shop-user-id", "u", "x-shop-role", "employee"), codes.OK},
	} {
		t.Run(v.name, func(t *testing.T) {
			_, err := intercept(metadata.NewIncomingContext(context.Background(), v.md), nil, info, func(ctx context.Context, _ any) (any, error) {
				if err := RequireCaller(ctx, "gateway"); err != nil {
					return nil, err
				}
				return nil, Employee(ctx)
			})
			if status.Code(err) != v.code {
				t.Fatalf("expected %s, got %v", v.code, err)
			}
		})
	}
}
