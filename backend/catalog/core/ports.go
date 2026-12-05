package core

import "context"

// Products is the input port of the catalog application.
type Products interface {
	List(context.Context, string, int, int) (ProductPage, error)
	Get(context.Context, string) (Product, error)
	GetMany(context.Context, []string) ([]Product, error)
	Create(context.Context, string, Product) (Product, error)
	Update(context.Context, string, Product, int64) (Product, error)
	Reserve(context.Context, string, []Item) (Reservation, error)
	Finalize(context.Context, string, string) (Reservation, error)
}

type Store interface {
	List(context.Context, string, int, int) (ProductPage, error)
	Get(context.Context, string) (Product, error)
	GetMany(context.Context, []string) ([]Product, error)
	Create(context.Context, Product) (Product, error)
	Update(context.Context, Product, int64) (Product, error)
	Reserve(context.Context, string, []Item, string) (Reservation, error)
	Finalize(context.Context, string, string) (Reservation, error)
}
