package core

import (
	"context"
	"errors"
	"net/url"
	"time"

	"musicshop/internal/platform/fault"
	"musicshop/internal/platform/value"
)

type Service struct {
	store       Store
	provider    Provider
	returnURL   string
	requireTest bool
	now         func() time.Time
}

func NewService(store Store, provider Provider, returnURL string, requireTest bool) *Service {
	return &Service{store: store, provider: provider, returnURL: returnURL, requireTest: requireTest, now: time.Now}
}
func (s *Service) Ensure(ctx context.Context, order string, amount int64, currency string) (Operation, error) {
	if !value.ValidID(order) || amount < 1 || amount > value.MaxPrice*value.MaxQuantity*100 || currency != "RUB" {
		return Operation{}, fault.New("invalid_argument", "invalid payment parameters")
	}
	returnURL, err := url.Parse(s.returnURL)
	if err != nil || returnURL.Host == "" || returnURL.User != nil {
		return Operation{}, fault.New("internal", "invalid payment return URL")
	}
	localHTTP := returnURL.Scheme == "http" && (returnURL.Hostname() == "localhost" || returnURL.Hostname() == "127.0.0.1" || returnURL.Hostname() == "::1")
	if returnURL.Scheme != "https" && !localHTTP {
		return Operation{}, fault.New("internal", "invalid payment return URL")
	}
	query := returnURL.Query()
	query.Set("order_id", order)
	returnURL.RawQuery = query.Encode()
	op, err := s.store.GetOrCreate(ctx, Operation{ID: value.ID(), OrderID: order, AmountMinor: amount, Currency: currency, Status: "creating", IdempotencyKey: value.ID(), ReturnURL: returnURL.String()})
	if err != nil {
		return op, err
	}
	if op.AmountMinor != amount || op.Currency != currency {
		return op, fault.New("conflict", "payment parameters differ from the original operation")
	}
	if op.ProviderID != "" || op.Status == "rejected" || op.Status == "manual_review" {
		return op, nil
	}
	token := value.ID()
	op, claimed, err := s.store.Claim(ctx, order, token)
	if err != nil {
		return op, err
	}
	if !claimed {
		return op, fault.New("unavailable", "payment creation is already being processed")
	}
	defer func() {
		clean, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		_ = s.store.Release(clean, order, token)
	}()
	// The first attempt is persisted by Claim before an external side effect.
	if op.FirstAttempt != nil && !s.now().Before(op.FirstAttempt.Add(24*time.Hour)) {
		return s.store.Mark(ctx, order, token, "manual_review")
	}
	result, err := s.provider.Create(ctx, ProviderRequest{OrderID: order, AmountMinor: amount, Currency: currency, IdempotencyKey: op.IdempotencyKey, ReturnURL: op.ReturnURL})
	if err != nil {
		var pe *ProviderError
		if errors.As(err, &pe) && pe.Definitive {
			return s.store.Mark(ctx, order, token, "rejected")
		}
		return op, fault.New("unavailable", "payment result is unknown; retry will use the same operation")
	}
	if err = s.validate(op, result, ""); err != nil {
		return op, err
	}
	return s.store.SaveCreated(ctx, order, token, result)
}
func (s *Service) Get(ctx context.Context, order string) (Operation, error) {
	if !value.ValidID(order) {
		return Operation{}, fault.New("invalid_argument", "invalid order id")
	}
	op, err := s.store.Get(ctx, order)
	if err != nil {
		return op, err
	}
	if op.ProviderID == "" {
		return s.Ensure(ctx, op.OrderID, op.AmountMinor, op.Currency)
	}
	if terminal(op.Status) {
		return op, nil
	}
	result, err := s.provider.Get(ctx, op.ProviderID)
	if err != nil {
		return op, fault.New("unavailable", "payment provider is temporarily unavailable")
	}
	if err = s.validate(op, result, op.ProviderID); err != nil {
		return op, err
	}
	return s.store.SaveStatus(ctx, order, result)
}
func terminal(status string) bool {
	return status == "succeeded" || status == "canceled" || status == "rejected" || status == "manual_review"
}
func (s *Service) validate(op Operation, p ProviderPayment, expected string) error {
	if p.ID == "" || (expected != "" && p.ID != expected) || p.OrderID != op.OrderID || p.AmountMinor != op.AmountMinor || p.Currency != op.Currency || (s.requireTest && !p.Test) {
		return fault.New("unavailable", "payment provider returned inconsistent or non-test payment data")
	}
	if p.Status != "pending" && p.Status != "succeeded" && p.Status != "canceled" {
		return fault.New("unavailable", "unsupported provider payment state")
	}
	if p.Status == "pending" && p.ConfirmationURL == "" {
		return fault.New("unavailable", "provider did not return a confirmation URL")
	}
	return nil
}
