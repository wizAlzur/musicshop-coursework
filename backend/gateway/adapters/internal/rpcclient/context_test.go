package rpcclient

import (
	"context"
	"testing"

	"musicshop/gateway/core"
	"musicshop/internal/platform/rpc"
)

func TestAdapterTranslatesConfirmedActorToRPCContext(t *testing.T) {
	u := core.User{ID: "customer-id", Role: "customer"}
	ctx := core.WithUser(context.Background(), u)
	actor := rpc.Actor(Context(ctx))
	if actor.ID != u.ID || actor.Role != u.Role {
		t.Fatal("confirmed identity lost at transport boundary", actor)
	}
	if actor := rpc.Actor(Context(context.Background())); actor.ID != "" || actor.Role != "" {
		t.Fatal("anonymous request gained identity", actor)
	}
}
