package rest

import (
	"net/http"

	"musicshop/gateway/adapters/rest/internal/respond"
	"musicshop/gateway/adapters/rest/middleware"
	"musicshop/gateway/core"
)

type Server struct {
	identity core.Identity
	catalog  core.Catalog
	ordering core.Ordering
	pingers  []core.Pinger
}

func New(identity core.Identity, catalog core.Catalog, ordering core.Ordering, pingers []core.Pinger) *Server {
	return &Server{identity: identity, catalog: catalog, ordering: ordering, pingers: pingers}
}

type endpoint func(http.ResponseWriter, *http.Request) error

func handle(next endpoint) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := next(w, r); err != nil {
			respond.Error(w, err)
		}
	})
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	auth := middleware.Auth(s.identity)
	limited := middleware.NewLimiter().Handler
	mux.Handle("GET /health", handle(s.health))
	mux.Handle("GET /ready", handle(s.ready))
	mux.Handle("GET /api/payment-return", handle(s.paymentReturn))
	mux.Handle("POST /api/auth/register", limited(handle(s.register)))
	mux.Handle("POST /api/auth/login", limited(handle(s.login)))
	mux.Handle("GET /api/auth/me", auth(handle(s.me)))
	mux.Handle("POST /api/auth/logout", auth(handle(s.logout)))
	mux.Handle("GET /api/products", handle(s.listProducts))
	mux.Handle("GET /api/products/{id}", handle(s.getProduct))
	mux.Handle("POST /api/products", auth(middleware.Employee(handle(s.createProduct))))
	mux.Handle("PATCH /api/products/{id}", auth(middleware.Employee(handle(s.updateProduct))))
	mux.Handle("GET /api/cart", auth(handle(s.getCart)))
	mux.Handle("POST /api/cart/items", auth(handle(s.addCartItem)))
	mux.Handle("PUT /api/cart/items/{id}", auth(handle(s.setCartItem)))
	mux.Handle("DELETE /api/cart/items/{id}", auth(handle(s.removeCartItem)))
	mux.Handle("DELETE /api/cart", auth(handle(s.clearCart)))
	mux.Handle("POST /api/orders", auth(handle(s.checkout)))
	mux.Handle("GET /api/orders", auth(handle(s.listOrders)))
	mux.Handle("GET /api/orders/{id}", auth(handle(s.getOrder)))
	mux.Handle("POST /api/orders/{id}/payment", auth(handle(s.startPayment)))
	return middleware.RequestContext(middleware.Recovery(mux))
}
