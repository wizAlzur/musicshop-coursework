package core

import (
	"context"
	"log/slog"
	"time"

	"musicshop/internal/platform/fault"
	"musicshop/internal/platform/value"
)

type Service struct {
	store    Store
	catalog  Catalog
	payments Payments
}

func NewService(store Store, catalog Catalog, payments Payments) *Service {
	return &Service{store: store, catalog: catalog, payments: payments}
}
func validUser(user string) error {
	if !value.ValidID(user) {
		return fault.New("unauthenticated", "authentication required")
	}
	return nil
}
func (s *Service) GetCart(ctx context.Context, user string) (Cart, error) {
	if err := validUser(user); err != nil {
		return Cart{}, err
	}
	cart, err := s.store.Cart(ctx, user)
	if err != nil {
		return cart, err
	}
	cart.Currency = "RUB"
	cart.TotalMinor = 0
	if len(cart.Items) == 0 {
		return cart, nil
	}
	ids := []string{}
	for _, i := range cart.Items {
		ids = append(ids, i.ProductID)
	}
	products, err := s.catalog.Products(ctx, ids)
	if err != nil {
		return cart, err
	}
	byID := map[string]Product{}
	for _, p := range products {
		byID[p.ID] = p
	}
	for i := range cart.Items {
		p, ok := byID[cart.Items[i].ProductID]
		if !ok {
			return cart, fault.New("not_found", "cart product no longer exists")
		}
		cart.Items[i].Name = p.Name
		cart.Items[i].PriceMinor = p.PriceMinor
		cart.Items[i].Available = p.Available
		cart.TotalMinor += cart.Items[i].Quantity * p.PriceMinor
	}
	return cart, nil
}
func (s *Service) ChangeCart(ctx context.Context, user, product, operation string, quantity int64) (Cart, error) {
	if err := validUser(user); err != nil {
		return Cart{}, err
	}
	if operation != "add" && operation != "set" && operation != "remove" && operation != "clear" {
		return Cart{}, fault.New("invalid_argument", "invalid cart operation")
	}
	if operation != "clear" && !value.ValidID(product) {
		return Cart{}, fault.New("invalid_argument", "invalid product id")
	}
	if (operation == "add" || operation == "set") && (quantity < 1 || quantity > value.MaxQuantity) {
		return Cart{}, fault.New("invalid_argument", "quantity must be between 1 and 999")
	}
	cart, err := s.store.Cart(ctx, user)
	if err != nil {
		return cart, err
	}
	existing := int64(0)
	for _, i := range cart.Items {
		if i.ProductID == product {
			existing = i.Quantity
		}
	}
	if operation == "add" {
		quantity += existing
	}
	if operation == "remove" || operation == "clear" {
		quantity = 0
	}
	if quantity > value.MaxQuantity {
		return Cart{}, fault.New("invalid_argument", "cart item quantity exceeds 999")
	}
	if quantity > 0 {
		products, err := s.catalog.Products(ctx, []string{product})
		if err != nil {
			return Cart{}, err
		}
		if len(products) != 1 || products[0].Available < quantity {
			return Cart{}, fault.New("conflict", "requested quantity is not available")
		}
		if existing == 0 && len(cart.Items) >= 100 {
			return Cart{}, fault.New("invalid_argument", "cart cannot contain more than 100 products")
		}
	}
	if err = s.store.MutateCart(ctx, user, product, quantity, cart.Version, operation == "clear"); err != nil {
		return Cart{}, err
	}
	return s.GetCart(ctx, user)
}
func (s *Service) Checkout(ctx context.Context, user, key string, version int64) (Order, error) {
	if err := validUser(user); err != nil {
		return Order{}, err
	}
	if !value.ValidKey(key) || version < 0 {
		return Order{}, fault.New("invalid_argument", "idempotency key and cart version are required")
	}
	if old, v, err := s.store.CheckoutResult(ctx, user, key); err == nil {
		if v != version {
			return Order{}, fault.New("conflict", "idempotency key was used with different parameters")
		}
		return old, nil
	} else if fault.Code(err) != "not_found" {
		return Order{}, err
	}
	cart, err := s.store.Cart(ctx, user)
	if err != nil {
		return Order{}, err
	}
	if cart.Version != version || len(cart.Items) == 0 {
		// A concurrent identical request may have committed after the first lookup.
		if old, v, e := s.store.CheckoutResult(ctx, user, key); e == nil && v == version {
			return old, nil
		}
		return Order{}, fault.New("conflict", "cart is empty or its version has changed")
	}
	ids := []string{}
	for _, i := range cart.Items {
		ids = append(ids, i.ProductID)
	}
	products, err := s.catalog.Products(ctx, ids)
	if err != nil {
		return Order{}, err
	}
	order := Order{ID: value.ID(), UserID: user, Currency: "RUB", Status: AwaitingPayment, Phase: "new", Items: []Line{}}
	byID := map[string]Product{}
	for _, p := range products {
		byID[p.ID] = p
	}
	for _, i := range cart.Items {
		p, ok := byID[i.ProductID]
		if !ok || i.Quantity < 1 || i.Quantity > value.MaxQuantity || p.Available < i.Quantity || p.PriceMinor < 1 || p.PriceMinor > value.MaxPrice || p.Currency != "RUB" {
			return Order{}, fault.New("conflict", "cart contains an unavailable product")
		}
		order.Items = append(order.Items, Line{ProductID: p.ID, Name: p.Name, Quantity: i.Quantity, PriceMinor: p.PriceMinor})
		order.TotalMinor += p.PriceMinor * i.Quantity
	}
	return s.store.CommitCheckout(ctx, user, key, version, order)
}
func (s *Service) GetOrder(ctx context.Context, user, id string) (Order, error) {
	if err := validUser(user); err != nil {
		return Order{}, err
	}
	if !value.ValidID(id) {
		return Order{}, fault.New("invalid_argument", "invalid order id")
	}
	return s.store.Order(ctx, user, id)
}
func (s *Service) ListOrders(ctx context.Context, user string) ([]Order, error) {
	if err := validUser(user); err != nil {
		return nil, err
	}
	return s.store.Orders(ctx, user)
}
func (s *Service) StartPayment(ctx context.Context, user, id string) (Order, error) {
	order, err := s.GetOrder(ctx, user, id)
	if err != nil {
		return order, err
	}
	if order.Status == Canceled {
		return order, fault.New("conflict", "canceled order cannot be paid")
	}
	if order.Status == Paid {
		return order, nil
	}
	order, err = s.store.Activate(ctx, user, id)
	if err != nil {
		return order, err
	}
	if err = s.Process(ctx, id); err != nil {
		slog.Warn("payment processing deferred", "order_id", id, "code", fault.Code(err))
	}
	return s.store.Order(ctx, user, id)
}
func (s *Service) Process(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	token := value.ID()
	order, claimed, err := s.store.Claim(ctx, id, token)
	if err != nil || !claimed {
		return err
	}
	defer func() {
		clean, stop := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer stop()
		_ = s.store.Release(clean, id, token)
	}()
	var payment Payment
	advance := func(phase, status, message string) error {
		if err := s.store.Advance(ctx, id, token, phase, status, payment, message); err != nil {
			return err
		}
		order.Phase = phase
		order.Status = status
		return nil
	}
	defer func() {
		if err != nil && order.Status == ProcessingPayment {
			clean, stop := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
			defer stop()
			_ = s.store.Advance(clean, id, token, order.Phase, ProcessingPayment, payment, "Payment processing will be retried")
		}
	}()
	for step := 0; step < 6; step++ {
		switch order.Phase {
		case "reserve":
			var state string
			state, err = s.catalog.Reserve(ctx, id, order.Items)
			if err != nil {
				return err
			}
			if state == "rejected" || state == "released" {
				err = advance("done", Canceled, "Products are no longer available")
				return err
			}
			if state != "reserved" && state != "confirmed" {
				err = fault.New("unavailable", "unexpected reservation state")
				return err
			}
			err = advance("ensure_payment", ProcessingPayment, "")
		case "ensure_payment":
			payment, err = s.payments.Ensure(ctx, id, order.TotalMinor, order.Currency)
			if err != nil {
				return err
			}
			err = advance(paymentPhase(payment.Status), ProcessingPayment, paymentMessage(payment.Status))
			if payment.Status == "pending" || payment.Status == "creating" || payment.Status == "manual_review" {
				return err
			}
		case "poll":
			payment, err = s.payments.Get(ctx, id)
			if err != nil {
				return err
			}
			err = advance(paymentPhase(payment.Status), ProcessingPayment, paymentMessage(payment.Status))
			if payment.Status == "pending" || payment.Status == "creating" || payment.Status == "manual_review" {
				return err
			}
		case "confirm":
			err = s.catalog.Confirm(ctx, id)
			if err != nil {
				return err
			}
			err = advance("done", Paid, "")
			return err
		case "release":
			err = s.catalog.Release(ctx, id)
			if err != nil {
				return err
			}
			err = advance("done", Canceled, "Payment was canceled")
			return err
		case "manual_review", "done":
			return nil
		default:
			err = fault.New("internal", "unknown payment workflow phase")
			return err
		}
		if err != nil {
			return err
		}
	}
	return nil
}
func paymentPhase(state string) string {
	switch state {
	case "succeeded":
		return "confirm"
	case "canceled", "rejected":
		return "release"
	case "manual_review":
		return "manual_review"
	case "creating":
		return "ensure_payment"
	default:
		return "poll"
	}
}
func paymentMessage(state string) string {
	if state == "manual_review" {
		return "Payment result requires reconciliation before another attempt"
	}
	return ""
}
func (s *Service) Reconcile(ctx context.Context) {
	ids, err := s.store.Pending(ctx, 50)
	if err != nil {
		slog.Error("load pending orders", "error", err)
		return
	}
	for _, id := range ids {
		if ctx.Err() != nil {
			return
		}
		if err = s.Process(ctx, id); err != nil {
			slog.Warn("retry payment workflow", "order_id", id, "code", fault.Code(err))
		}
	}
}
