package rest

import (
	"net/http"
	"time"

	"musicshop/gateway/adapters/rest/internal/respond"
	"musicshop/gateway/core"
	"musicshop/internal/platform/fault"
)

func orderDTO(o core.Order) any {
	items := []any{}
	for _, i := range o.Items {
		items = append(items, map[string]any{"product_id": i.ProductID, "name": i.Name, "quantity": i.Quantity, "price_minor": i.PriceMinor})
	}
	return map[string]any{"id": o.ID, "user_id": o.UserID, "items": items, "total_minor": o.TotalMinor, "currency": o.Currency, "status": o.Status, "payment_id": o.PaymentID, "confirmation_url": o.ConfirmationURL, "payment_message": o.PaymentMessage, "created_at": o.CreatedAt.UTC().Format(time.RFC3339)}
}
func (s *Server) checkout(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		Version *int64 `json:"cart_version"`
	}
	if err := decode(w, r, &input); err != nil {
		return err
	}
	if input.Version == nil {
		return fault.New("invalid_argument", "cart_version is required")
	}
	v, err := s.ordering.Checkout(r.Context(), r.Header.Get("Idempotency-Key"), *input.Version)
	if err != nil {
		return err
	}
	respond.JSON(w, 201, orderDTO(v))
	return nil
}
func (s *Server) getOrder(w http.ResponseWriter, r *http.Request) error {
	v, err := s.ordering.GetOrder(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	respond.JSON(w, 200, orderDTO(v))
	return nil
}
func (s *Server) listOrders(w http.ResponseWriter, r *http.Request) error {
	v, err := s.ordering.ListOrders(r.Context())
	if err != nil {
		return err
	}
	items := []any{}
	for _, o := range v {
		items = append(items, orderDTO(o))
	}
	respond.JSON(w, 200, map[string]any{"items": items})
	return nil
}
func (s *Server) startPayment(w http.ResponseWriter, r *http.Request) error {
	v, err := s.ordering.StartPayment(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	status := 200
	if v.ConfirmationURL == "" && v.Status == "processing_payment" {
		status = 202
	}
	respond.JSON(w, status, orderDTO(v))
	return nil
}
