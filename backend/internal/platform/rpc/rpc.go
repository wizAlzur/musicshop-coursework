package rpc

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"musicshop/internal/platform/fault"
)

type Principal struct{ ID, Role, Caller string }
type principalKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}
func Actor(ctx context.Context) Principal { p, _ := ctx.Value(principalKey{}).(Principal); return p }
func RequireCaller(ctx context.Context, caller string) error {
	if Actor(ctx).Caller != caller {
		return fault.New("forbidden", "operation is not allowed for this service")
	}
	return nil
}
func User(ctx context.Context) (Principal, error) {
	p := Actor(ctx)
	if p.ID == "" {
		return p, fault.New("unauthenticated", "authentication required")
	}
	return p, nil
}
func Employee(ctx context.Context) error {
	p, err := User(ctx)
	if err != nil {
		return err
	}
	if p.Role != "employee" {
		return fault.New("forbidden", "employee role required")
	}
	return nil
}

var grpcCodes = map[string]codes.Code{"invalid_argument": codes.InvalidArgument, "unauthenticated": codes.Unauthenticated, "forbidden": codes.PermissionDenied, "not_found": codes.NotFound, "conflict": codes.AlreadyExists, "unavailable": codes.Unavailable, "internal": codes.Internal}

func ToStatus(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return status.Error(codes.DeadlineExceeded, "request timed out")
	}
	if errors.Is(err, context.Canceled) {
		return status.Error(codes.Canceled, "request canceled")
	}
	return status.Error(grpcCodes[fault.Code(err)], fault.Message(err))
}
func FromStatus(err error) error {
	if err == nil {
		return nil
	}
	s, ok := status.FromError(err)
	if !ok {
		return fault.New("unavailable", "service unavailable")
	}
	for name, code := range grpcCodes {
		if s.Code() == code {
			return fault.New(name, s.Message())
		}
	}
	return fault.New("unavailable", "service unavailable")
}
func interceptor(keys map[string]string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (res any, err error) {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("RPC panic", "method", info.FullMethod, "panic", r)
				res = nil
				err = status.Error(codes.Internal, "internal server error")
			}
		}()
		if info.FullMethod == "/grpc.health.v1.Health/Check" {
			return handler(ctx, req)
		}
		md, _ := metadata.FromIncomingContext(ctx)
		first := func(k string) string {
			v := md.Get(k)
			if len(v) != 1 {
				return ""
			}
			return v[0]
		}
		caller, key := first("x-shop-caller"), first("x-shop-key")
		expected := keys[caller]
		if expected == "" || subtle.ConstantTimeCompare([]byte(key), []byte(expected)) != 1 {
			return nil, status.Error(codes.Unauthenticated, "invalid service credentials")
		}
		ctx = WithPrincipal(ctx, Principal{ID: first("x-shop-user-id"), Role: first("x-shop-role"), Caller: caller})
		res, err = handler(ctx, req)
		if err != nil {
			if fault.Code(err) == "internal" {
				slog.Error("RPC error", "method", info.FullMethod, "error", err)
			}
			return nil, ToStatus(err)
		}
		return res, nil
	}
}
func Dial(address, caller, key string) (*grpc.ClientConn, error) {
	return grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithUnaryInterceptor(func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		p := Actor(ctx)
		ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-shop-caller", caller, "x-shop-key", key, "x-shop-user-id", p.ID, "x-shop-role", p.Role))
		if _, ok := ctx.Deadline(); !ok {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
		}
		return FromStatus(invoker(ctx, method, req, reply, cc, opts...))
	}))
}
func Context() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}
func Serve(ctx context.Context, address string, keys map[string]string, register func(*grpc.Server)) error {
	lis, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	s := grpc.NewServer(grpc.UnaryInterceptor(interceptor(keys)), grpc.MaxRecvMsgSize(1<<20))
	register(s)
	h := health.NewServer()
	healthpb.RegisterHealthServer(s, h)
	h.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	go func() {
		<-ctx.Done()
		h.Shutdown()
		done := make(chan struct{})
		go func() { s.GracefulStop(); close(done) }()
		select {
		case <-done:
		case <-time.After(8 * time.Second):
			s.Stop()
		}
	}()
	slog.Info("gRPC ready", "address", address)
	return s.Serve(lis)
}
