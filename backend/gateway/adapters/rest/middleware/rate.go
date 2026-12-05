package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"musicshop/gateway/adapters/rest/internal/respond"
)

type rateWindow struct {
	start time.Time
	count int
}
type Limiter struct {
	mu      sync.Mutex
	windows map[string]rateWindow
}

func NewLimiter() *Limiter { return &Limiter{windows: map[string]rateWindow{}} }
func (l *Limiter) allow(remote string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	host, _, _ := net.SplitHostPort(remote)
	now := time.Now()
	v := l.windows[host]
	if now.Sub(v.start) > time.Minute {
		v = rateWindow{start: now}
	}
	v.count++
	l.windows[host] = v
	if len(l.windows) > 10000 {
		for key, item := range l.windows {
			if now.Sub(item.start) > time.Minute {
				delete(l.windows, key)
			}
		}
	}
	return v.count <= 60
}
func (l *Limiter) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.allow(r.RemoteAddr) {
			respond.JSON(w, 429, map[string]any{"error": map[string]string{"code": "rate_limited", "message": "too many authentication requests"}})
			return
		}
		next.ServeHTTP(w, r)
	})
}
