package core

import (
	"context"
	"errors"
	"net/url"
	"testing"
	"time"

	"musicshop/internal/platform/fault"
	"musicshop/internal/platform/value"
)

type memoryStore struct {
	Store
	op      Operation
	saved   int
	created bool
}

func (m *memoryStore) GetOrCreate(_ context.Context, op Operation) (Operation, error) {
	if !m.created {
		m.op = op
		m.created = true
	}
	return m.op, nil
}
func (m *memoryStore) Get(context.Context, string) (Operation, error) { return m.op, nil }
func (m *memoryStore) Claim(context.Context, string, string) (Operation, bool, error) {
	if m.op.FirstAttempt == nil {
		now := time.Now()
		m.op.FirstAttempt = &now
	}
	return m.op, true, nil
}
func (m *memoryStore) Release(context.Context, string, string) error { return nil }
func (m *memoryStore) Mark(_ context.Context, _, _, state string) (Operation, error) {
	m.op.Status = state
	return m.op, nil
}
func (m *memoryStore) SaveCreated(_ context.Context, _, _ string, p ProviderPayment) (Operation, error) {
	m.saved++
	m.op.ProviderID = p.ID
	m.op.Status = p.Status
	return m.op, nil
}
func (m *memoryStore) SaveStatus(_ context.Context, _ string, p ProviderPayment) (Operation, error) {
	m.saved++
	m.op.Status = p.Status
	return m.op, nil
}

type providerStub struct {
	requests []ProviderRequest
	result   ProviderPayment
	err      error
	gets     int
}

func (p *providerStub) Create(_ context.Context, r ProviderRequest) (ProviderPayment, error) {
	p.requests = append(p.requests, r)
	return p.result, p.err
}
func (p *providerStub) Get(context.Context, string) (ProviderPayment, error) {
	p.gets++
	return p.result, p.err
}

func TestUnknownCreateRetriesFrozenOperation(t *testing.T) {
	ctx := context.Background()
	store, provider := &memoryStore{}, &providerStub{err: errors.New("lost response")}
	svc := NewService(store, provider, "https://shop.test/return", true)
	order := value.ID()
	if _, err := svc.Ensure(ctx, order, 12501, "RUB"); fault.Code(err) != "unavailable" {
		t.Fatal(err)
	}
	provider.err = nil
	provider.result = ProviderPayment{ID: "provider-1", OrderID: order, AmountMinor: 12501, Currency: "RUB", Status: "pending", Test: true, ConfirmationURL: "https://pay.test/1"}
	// A configuration change must not change an already persisted request.
	svc.returnURL = "https://different.test/return"
	op, err := svc.Ensure(ctx, order, 12501, "RUB")
	if err != nil || op.ProviderID != "provider-1" {
		t.Fatalf("%+v %v", op, err)
	}
	if len(provider.requests) != 2 || provider.requests[0] != provider.requests[1] {
		t.Fatal("retry changed external request")
	}
	if _, err = svc.Ensure(ctx, order, 12501, "RUB"); err != nil || len(provider.requests) != 2 {
		t.Fatal("recreated known payment", err)
	}
	if _, err = svc.Ensure(ctx, order, 1, "RUB"); fault.Code(err) != "conflict" {
		t.Fatal("accepted changed amount", err)
	}
}

func TestUnknownPaymentAfterIdempotencyWindowRequiresReview(t *testing.T) {
	first := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	order := value.ID()
	store := &memoryStore{created: true, op: Operation{ID: value.ID(), OrderID: order, AmountMinor: 100, Currency: "RUB", Status: "creating", FirstAttempt: &first}}
	provider := &providerStub{}
	svc := NewService(store, provider, "https://shop.test/return", true)
	svc.now = func() time.Time { return first.Add(24 * time.Hour) }
	op, err := svc.Ensure(context.Background(), order, 100, "RUB")
	if err != nil || op.Status != "manual_review" || len(provider.requests) != 0 {
		t.Fatalf("unsafe new attempt: %+v %v", op, err)
	}
}

func TestInconsistentProviderResponseCannotBePersisted(t *testing.T) {
	for _, field := range []string{"order", "amount", "currency", "test", "status", "url", "id"} {
		t.Run(field, func(t *testing.T) {
			order := value.ID()
			p := ProviderPayment{ID: "p1", OrderID: order, AmountMinor: 100, Currency: "RUB", Test: true, Status: "pending", ConfirmationURL: "https://pay.test"}
			switch field {
			case "order":
				p.OrderID = value.ID()
			case "amount":
				p.AmountMinor = 1
			case "currency":
				p.Currency = "USD"
			case "test":
				p.Test = false
			case "status":
				p.Status = "waiting_for_capture"
			case "url":
				p.ConfirmationURL = ""
			case "id":
				p.ID = ""
			}
			store := &memoryStore{}
			_, err := NewService(store, &providerStub{result: p}, "https://shop.test", true).Ensure(context.Background(), order, 100, "RUB")
			if fault.Code(err) != "unavailable" || store.saved != 0 {
				t.Fatalf("saved inconsistent payment: %v", err)
			}
		})
	}
}

func TestTerminalResultDoesNotConsultProviderAgain(t *testing.T) {
	for _, state := range []string{"succeeded", "canceled"} {
		store := &memoryStore{op: Operation{OrderID: value.ID(), ProviderID: "p1", Status: state}}
		provider := &providerStub{result: ProviderPayment{Status: "pending"}}
		op, err := NewService(store, provider, "https://shop.test", true).Get(context.Background(), store.op.OrderID)
		if err != nil || op.Status != state || provider.gets != 0 {
			t.Fatal("terminal state changed", err)
		}
	}
}

func TestPaymentReturnURLAllowsLocalViteAndRejectsUnsafeTargets(t *testing.T) {
	for _, tc := range []struct {
		url   string
		valid bool
	}{
		{"https://shop.test/return", true},
		{"http://127.0.0.1:5173/api/payment-return", true},
		{"http://localhost:5173/api/payment-return", true},
		{"http://example.com/return", false},
		{"https://user:password@shop.test/return", false},
		{"javascript:alert(1)", false},
	} {
		t.Run(tc.url, func(t *testing.T) {
			order := value.ID()
			store := &memoryStore{}
			provider := &providerStub{result: ProviderPayment{ID: "p1", OrderID: order, AmountMinor: 100,
				Currency: "RUB", Status: "pending", Test: true, ConfirmationURL: "https://pay.test/1"}}
			_, err := NewService(store, provider, tc.url, true).Ensure(context.Background(), order, 100, "RUB")
			if !tc.valid {
				if err == nil || store.created || len(provider.requests) != 0 {
					t.Fatal("invalid return URL caused a payment request")
				}
				return
			}
			if err != nil || len(provider.requests) != 1 {
				t.Fatalf("valid return URL rejected: %v", err)
			}
			parsed, err := url.Parse(provider.requests[0].ReturnURL)
			if err != nil || parsed.Query().Get("order_id") != order {
				t.Fatal("return URL lost its order ID")
			}
		})
	}
}
