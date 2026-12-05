package middleware

import (
	"net/http"
	"strings"

	"musicshop/gateway/adapters/rest/internal/respond"
	"musicshop/gateway/core"
	"musicshop/internal/platform/fault"
)

func Bearer(r *http.Request) string {
	parts := strings.Fields(r.Header.Get("Authorization"))
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}
	return ""
}
func Auth(identity core.Identity) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := Bearer(r)
			if token == "" {
				respond.Error(w, fault.New("unauthenticated", "Bearer token required"))
				return
			}
			user, err := identity.Authenticate(r.Context(), token)
			if err != nil {
				respond.Error(w, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(core.WithUser(r.Context(), user)))
		})
	}
}
func Employee(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if core.Actor(r.Context()).Role != "employee" {
			respond.Error(w, fault.New("forbidden", "employee role required"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
