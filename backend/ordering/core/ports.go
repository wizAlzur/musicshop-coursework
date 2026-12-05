package core

import "context"

// Orders exposes user operations to the gRPC adapter.
type Orders interface {
	GetCart(context.Context, string) (Cart, error)
	ChangeCart(context.Context, string, string, string, int64) (Cart, error)
	Checkout(context.Context, string, string, int64) (Order, error)
	GetOrder(context.Context, string, string) (Order, error)
	ListOrders(context.Context, string) ([]Order, error)
	StartPayment(context.Context, string, string) (Order, error)
}

// Reconciler is the background input port of the same application.
type Reconciler interface{ Reconcile(context.Context) }

type Store interface {
	Cart(context.Context, string) (Cart, error)
	MutateCart(context.Context, string, string, int64, int64, bool) error
	CheckoutResult(context.Context, string, string) (Order, int64, error)
	CommitCheckout(context.Context, string, string, int64, Order) (Order, error)
	Order(context.Context, string, string) (Order, error)
	Orders(context.Context, string) ([]Order, error)
	Activate(context.Context, string, string) (Order, error)
	Claim(context.Context, string, string) (Order, bool, error)
	Advance(context.Context, string, string, string, string, Payment, string) error
	Release(context.Context, string, string) error
	Pending(context.Context, int) ([]string, error)
}
type Catalog interface {
	Products(context.Context, []string) ([]Product, error)
	Reserve(context.Context, string, []Line) (string, error)
	Confirm(context.Context, string) error
	Release(context.Context, string) error
}
type Payments interface {
	Ensure(context.Context, string, int64, string) (Payment, error)
	Get(context.Context, string) (Payment, error)
}
