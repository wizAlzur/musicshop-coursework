package core

import "context"

// Payments is the input port used by Ordering through the gRPC adapter.
type Payments interface {
	Ensure(context.Context, string, int64, string) (Operation, error)
	Get(context.Context, string) (Operation, error)
}

type Store interface {
	GetOrCreate(context.Context, Operation) (Operation, error)
	Get(context.Context, string) (Operation, error)
	Claim(context.Context, string, string) (Operation, bool, error)
	Release(context.Context, string, string) error
	SaveCreated(context.Context, string, string, ProviderPayment) (Operation, error)
	SaveStatus(context.Context, string, ProviderPayment) (Operation, error)
	Mark(context.Context, string, string, string) (Operation, error)
}
type Provider interface {
	Create(context.Context, ProviderRequest) (ProviderPayment, error)
	Get(context.Context, string) (ProviderPayment, error)
}
