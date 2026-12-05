package respond

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"musicshop/internal/platform/fault"
)

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func Error(w http.ResponseWriter, err error) {
	statuses := map[string]int{"invalid_argument": 400, "unauthenticated": 401, "forbidden": 403, "not_found": 404, "conflict": 409, "unavailable": 503, "internal": 500}
	code := fault.Code(err)
	status := statuses[code]
	if status == 0 {
		status = 500
	}
	if status == 500 {
		slog.Error("HTTP request failed", "error", err)
	}
	if status == 401 {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	JSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": fault.Message(err)}, "request_id": w.Header().Get("X-Request-ID")})
}
