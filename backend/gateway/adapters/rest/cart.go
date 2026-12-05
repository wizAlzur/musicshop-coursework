package rest

import (
	"net/http"

	"musicshop/gateway/adapters/rest/internal/respond"
	"musicshop/gateway/core"
)

func cartDTO(c core.Cart) any {
	items := []any{}
	for _, i := range c.Items {
		items = append(items, map[string]any{"product_id": i.ProductID, "name": i.Name, "quantity": i.Quantity, "price_minor": i.PriceMinor, "available": i.Available})
	}
	return map[string]any{"version": c.Version, "items": items, "total_minor": c.TotalMinor, "currency": c.Currency}
}
func (s *Server) getCart(w http.ResponseWriter, r *http.Request) error {
	c, err := s.ordering.GetCart(r.Context())
	if err != nil {
		return err
	}
	respond.JSON(w, 200, cartDTO(c))
	return nil
}
func (s *Server) changeCart(w http.ResponseWriter, r *http.Request, operation string) error {
	input := struct {
		ProductID string `json:"product_id"`
		Quantity  int64  `json:"quantity"`
	}{ProductID: r.PathValue("id")}
	if operation == "add" {
		if err := decode(w, r, &input); err != nil {
			return err
		}
	} else if operation == "set" {
		var q struct {
			Quantity int64 `json:"quantity"`
		}
		if err := decode(w, r, &q); err != nil {
			return err
		}
		input.Quantity = q.Quantity
	}
	c, err := s.ordering.ChangeCart(r.Context(), input.ProductID, operation, input.Quantity)
	if err != nil {
		return err
	}
	respond.JSON(w, 200, cartDTO(c))
	return nil
}
func (s *Server) addCartItem(w http.ResponseWriter, r *http.Request) error {
	return s.changeCart(w, r, "add")
}
func (s *Server) setCartItem(w http.ResponseWriter, r *http.Request) error {
	return s.changeCart(w, r, "set")
}
func (s *Server) removeCartItem(w http.ResponseWriter, r *http.Request) error {
	return s.changeCart(w, r, "remove")
}
func (s *Server) clearCart(w http.ResponseWriter, r *http.Request) error {
	return s.changeCart(w, r, "clear")
}
