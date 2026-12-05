package rest

import (
	"context"
	"net/http"
	"time"

	"musicshop/gateway/adapters/rest/internal/respond"
	"musicshop/internal/platform/fault"
)

func (s *Server) health(w http.ResponseWriter, r *http.Request) error {
	respond.JSON(w, 200, map[string]string{"status": "ok"})
	return nil
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	for _, pinger := range s.pingers {
		if err := pinger.Ping(ctx); err != nil {
			return fault.New("unavailable", "a backend service is not ready")
		}
	}
	respond.JSON(w, 200, map[string]string{"status": "ready"})
	return nil
}
func (s *Server) paymentReturn(w http.ResponseWriter, r *http.Request) error {
	respond.JSON(w, 200, map[string]string{"message": "Return from the provider does not confirm payment. Query your order through the authenticated API.", "next": "GET /api/orders/{id}"})
	return nil
}
