package core

import (
	"context"
	"time"
)

// Accounts is the input port used by the gRPC adapter.
type Accounts interface {
	Register(context.Context, string, string, string) (User, error)
	Login(context.Context, string, string) (Session, error)
	Authenticate(context.Context, string) (User, error)
	Logout(context.Context, string) error
}

type Store interface {
	CreateUser(context.Context, User) (User, error)
	FindUser(context.Context, string) (User, error)
	CreateSession(context.Context, string, string, time.Time) error
	SessionUser(context.Context, string) (User, error)
	DeleteSession(context.Context, string) error
	EnsureEmployee(context.Context, User) error
}
type Passwords interface {
	Hash(string) ([]byte, error)
	Verify([]byte, string) bool
}
