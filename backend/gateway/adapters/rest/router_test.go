package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"musicshop/gateway/core"
	"musicshop/internal/platform/fault"
)

type identityStub struct {
	core.Identity
	revoked bool
}

func (i *identityStub) Authenticate(_ context.Context, token string) (core.User, error) {
	if i.revoked || (token != "customer" && token != "employee") {
		return core.User{}, fault.New("unauthenticated", "invalid session")
	}
	return core.User{ID: "user-1", Role: token}, nil
}
func (i *identityStub) Logout(context.Context, string) error { i.revoked = true; return nil }

type orderingStub struct {
	core.Ordering
	actor   core.User
	key     string
	version int64
}

func (o *orderingStub) Checkout(ctx context.Context, key string, version int64) (core.Order, error) {
	o.actor, o.key, o.version = core.Actor(ctx), key, version
	return core.Order{ID: "order-1", UserID: o.actor.ID, TotalMinor: 12501, Currency: "RUB", Status: "pending_payment", CreatedAt: time.Unix(100, 0), Items: []core.OrderItem{{ProductID: "product-1", Name: "Гитара", Quantity: 1, PriceMinor: 12501}}}, nil
}

type catalogStub struct {
	core.Catalog
	created         int
	actor           core.User
	updated         core.Product
	expectedVersion int64
}

func (c *catalogStub) Get(context.Context, string) (core.Product, error) {
	return core.Product{ID: "product-1", Name: "Гитара", PriceMinor: 12501, Currency: "RUB", Stock: 4, Version: 7}, nil
}
func (c *catalogStub) Create(ctx context.Context, p core.Product) (core.Product, error) {
	c.created++
	c.actor = core.Actor(ctx)
	return p, nil
}
func (c *catalogStub) Update(_ context.Context, p core.Product, version int64) (core.Product, error) {
	c.updated, c.expectedVersion = p, version
	return p, nil
}

type brokenPinger struct{}

func (brokenPinger) Ping(context.Context) error { return errors.New("unavailable") }

func send(handler http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	r.Header.Set("Idempotency-Key", "stable-key")
	// Neither the user nor the role is accepted from caller-supplied headers.
	r.Header.Set("X-Shop-User-ID", "attacker")
	r.Header.Set("X-Shop-Role", "employee")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}
func TestCheckoutUsesConfirmedIdentityAndPreservesRESTContract(t *testing.T) {
	orders := &orderingStub{}
	h := New(&identityStub{}, nil, orders, nil).Handler()
	w := send(h, "POST", "/api/orders", `{"cart_version":4}`, "customer")
	if w.Code != 201 || orders.actor.ID != "user-1" || orders.actor.Role != "customer" || orders.key != "stable-key" || orders.version != 4 {
		t.Fatalf("unexpected checkout: %d %s %+v", w.Code, w.Body.String(), orders)
	}
	var body struct {
		Total json.RawMessage  `json:"total_minor"`
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if string(body.Total) != "12501" || len(body.Items) != 1 || body.Items[0]["name"] != "Гитара" || w.Header().Get("X-Request-ID") == "" {
		t.Fatal("REST representation changed", w.Body.String())
	}
	for _, v := range []struct {
		body, token string
		status      int
	}{{`{"cart_version":4}`, "", 401}, {`{"cart_version":4,"total_minor":1}`, "customer", 400}} {
		if got := send(h, "POST", "/api/orders", v.body, v.token); got.Code != v.status {
			t.Fatal(got.Code, got.Body.String())
		}
	}
}
func TestEmployeeAccessAndPartialProductUpdateUsePorts(t *testing.T) {
	catalog := &catalogStub{}
	h := New(&identityStub{}, catalog, nil, nil).Handler()
	if w := send(h, "POST", "/api/products", `{"name":"x","price_minor":100,"stock":1}`, "customer"); w.Code != 403 || catalog.created != 0 {
		t.Fatal("customer bypassed role check")
	}
	if w := send(h, "POST", "/api/products", `{"name":"x","price_minor":100,"stock":1}`, "employee"); w.Code != 201 || catalog.actor.Role != "employee" {
		t.Fatal(w.Code, w.Body.String())
	}
	w := send(h, "PATCH", "/api/products/product-1", `{"price_minor":22001,"version":6}`, "employee")
	if w.Code != 200 || catalog.updated.PriceMinor != 22001 || catalog.updated.Name != "Гитара" || catalog.updated.Stock != 4 || catalog.expectedVersion != 6 {
		t.Fatalf("partial update changed: %d %+v", w.Code, catalog)
	}
}
func TestLogoutRevocationAndDependencyReadiness(t *testing.T) {
	h := New(&identityStub{}, nil, nil, []core.Pinger{brokenPinger{}}).Handler()
	if w := send(h, "GET", "/ready", "", ""); w.Code != 503 {
		t.Fatal("unavailable dependency reported ready")
	}
	if w := send(h, "POST", "/api/auth/logout", "", "customer"); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w := send(h, "GET", "/api/auth/me", "", "customer"); w.Code != 401 {
		t.Fatal("revoked session still works")
	}
}
