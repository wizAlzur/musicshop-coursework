package core

import "context"

type userKey struct{}

// WithUser carries the identity confirmed by the authentication adapter.
func WithUser(ctx context.Context, user User) context.Context {
	return context.WithValue(ctx, userKey{}, user)
}
func Actor(ctx context.Context) User {
	u, _ := ctx.Value(userKey{}).(User)
	return u
}
