package core

import "context"

// These ports use Gateway's own models. Transport types belong to adapters.
type Identity interface {
	Register(context.Context, string, string, string) (User, error)
	Login(context.Context, string, string) (Session, error)
	Authenticate(context.Context, string) (User, error)
	Logout(context.Context, string) error
}
type Catalog interface {
	List(context.Context, string, int, int) (ProductPage, error)
	Get(context.Context, string) (Product, error)
	Create(context.Context, Product) (Product, error)
	Update(context.Context, Product, int64) (Product, error)
}
type Ordering interface {
	GetCart(context.Context) (Cart, error)
	ChangeCart(context.Context, string, string, int64) (Cart, error)
	Checkout(context.Context, string, int64) (Order, error)
	GetOrder(context.Context, string) (Order, error)
	ListOrders(context.Context) ([]Order, error)
	StartPayment(context.Context, string) (Order, error)
}
type Pinger interface{ Ping(context.Context) error }
