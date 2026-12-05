package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"musicshop/gateway/adapters/rest/internal/respond"
	"musicshop/internal/platform/fault"
	"musicshop/internal/platform/value"
)

func RequestContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Request-ID", value.ID())
		ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				slog.Error("HTTP panic", "path", r.URL.Path, "panic", p)
				respond.Error(w, fault.New("internal", "internal server error"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
