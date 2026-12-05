package core

import (
	"context"
	"errors"
	"testing"

	"musicshop/internal/platform/fault"
	"musicshop/internal/platform/value"
)

type workflowStore struct {
	Store
	order    Order
	failPaid bool
}

func (m *workflowStore) Claim(context.Context, string, string) (Order, bool, error) {
	return m.order, m.order.Status == ProcessingPayment, nil
}
func (m *workflowStore) Advance(_ context.Context, _, _, phase, status string, p Payment, _ string) error {
	if status == Paid && m.failPaid {
		m.failPaid = false
		return errors.New("lost database connection after Catalog confirmation")
	}
	m.order.Phase, m.order.Status = phase, status
	return nil
}
func (m *workflowStore) Release(context.Context, string, string) error { return nil }

type inventoryStub struct {
	Catalog
	state                          string
	confirmed                      bool
	decrements, confirms, releases int
}

func (c *inventoryStub) Reserve(context.Context, string, []Line) (string, error) { return c.state, nil }
func (c *inventoryStub) Confirm(context.Context, string) error {
	c.confirms++
	if !c.confirmed {
		c.confirmed = true
		c.decrements++
	}
	return nil
}
func (c *inventoryStub) Release(context.Context, string) error { c.releases++; return nil }

type paymentStub struct {
	Payments
	state   string
	ensures int
}

func (p *paymentStub) Ensure(context.Context, string, int64, string) (Payment, error) {
	p.ensures++
	return Payment{ID: value.ID(), Status: p.state}, nil
}
func (p *paymentStub) Get(context.Context, string) (Payment, error) {
	return Payment{Status: p.state}, nil
}

func TestWorkflowResumesAfterCatalogConfirmedBeforeLocalCommit(t *testing.T) {
	store := &workflowStore{order: Order{ID: value.ID(), Status: ProcessingPayment, Phase: "reserve", TotalMinor: 100, Currency: "RUB"}, failPaid: true}
	catalog, payments := &inventoryStub{state: "reserved"}, &paymentStub{state: "succeeded"}
	svc := NewService(store, catalog, payments)
	if err := svc.Process(context.Background(), store.order.ID); err == nil {
		t.Fatal("expected interrupted local commit")
	}
	if store.order.Phase != "confirm" || store.order.Status != ProcessingPayment {
		t.Fatal("lost durable resume point", store.order)
	}
	if err := svc.Process(context.Background(), store.order.ID); err != nil {
		t.Fatal(err)
	}
	if store.order.Status != Paid || catalog.confirms != 2 || catalog.decrements != 1 || payments.ensures != 1 {
		t.Fatal("unsafe recovery", store.order, catalog, payments)
	}
}

func TestUnknownPaymentKeepsReservationAndConfirmedCancelReleasesIt(t *testing.T) {
	store := &workflowStore{order: Order{ID: value.ID(), Status: ProcessingPayment, Phase: "reserve"}}
	catalog, payments := &inventoryStub{state: "reserved"}, &paymentStub{state: "creating"}
	svc := NewService(store, catalog, payments)
	if err := svc.Process(context.Background(), store.order.ID); err != nil {
		t.Fatal(err)
	}
	if store.order.Phase != "ensure_payment" || catalog.releases != 0 {
		t.Fatal("released stock on unknown payment")
	}
	payments.state = "canceled"
	if err := svc.Process(context.Background(), store.order.ID); err != nil {
		t.Fatal(err)
	}
	if store.order.Status != Canceled || catalog.releases != 1 || catalog.confirms != 0 {
		t.Fatal("cancellation did not compensate reservation")
	}
}

func TestRejectedReservationCannotCreatePayment(t *testing.T) {
	store := &workflowStore{order: Order{ID: value.ID(), Status: ProcessingPayment, Phase: "reserve"}}
	catalog, payments := &inventoryStub{state: "rejected"}, &paymentStub{state: "pending"}
	if err := NewService(store, catalog, payments).Process(context.Background(), store.order.ID); err != nil {
		t.Fatal(err)
	}
	if store.order.Status != Canceled || payments.ensures != 0 {
		t.Fatal("created payment without inventory")
	}
}

type checkoutStore struct {
	Store
	cart      Cart
	committed Order
}

func (m *checkoutStore) CheckoutResult(context.Context, string, string) (Order, int64, error) {
	return Order{}, 0, fault.New("not_found", "missing")
}
func (m *checkoutStore) Cart(context.Context, string) (Cart, error) { return m.cart, nil }
func (m *checkoutStore) CommitCheckout(_ context.Context, _, _ string, _ int64, o Order) (Order, error) {
	m.committed = o
	return o, nil
}

type productStub struct {
	Catalog
	product Product
}

func (c *productStub) Products(context.Context, []string) ([]Product, error) {
	return []Product{c.product}, nil
}

func TestCheckoutUsesAuthoritativeCatalogValues(t *testing.T) {
	id := value.ID()
	store := &checkoutStore{cart: Cart{Version: 4, Items: []Line{{ProductID: id, Name: "stale", Quantity: 3, PriceMinor: 1}}}}
	catalog := &productStub{product: Product{ID: id, Name: "Actual product", PriceMinor: 12301, Available: 3, Currency: "RUB"}}
	o, err := NewService(store, catalog, nil).Checkout(context.Background(), value.ID(), "checkout-key", 4)
	if err != nil || o.TotalMinor != 36903 || o.Items[0].Name != "Actual product" || o.Items[0].PriceMinor != 12301 {
		t.Fatal("untrusted cart snapshot used", o, err)
	}
	catalog.product.Available = 2
	if _, err = NewService(store, catalog, nil).Checkout(context.Background(), value.ID(), "another-key", 4); fault.Code(err) != "conflict" {
		t.Fatal("accepted unavailable stock", err)
	}
}
