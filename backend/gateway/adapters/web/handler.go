package web

import (
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"strings"

	"musicshop/internal/platform/value"
)

// Handler serves the built browser client alongside the Gateway API.
func Handler(api http.Handler, directory string) (http.Handler, error) {
	files := os.DirFS(directory)
	mux := http.NewServeMux()
	serve := func(name string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Referrer-Policy", "same-origin")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' https: http:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
			if strings.HasSuffix(name, ".html") {
				w.Header().Set("Cache-Control", "no-cache")
			}
			http.ServeFileFS(w, r, files, name)
		}
	}
	mux.HandleFunc("GET /{$}", serve("index.html"))
	for _, name := range []string{"index.html", "catalog.html", "auth.html", "cart.html", "orders.html", "payment-result.html"} {
		if info, err := fs.Stat(files, name); err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("web build is missing %s in %s", name, directory)
		}
		mux.HandleFunc("GET /"+name, serve(name))
	}
	mux.HandleFunc("GET /assets/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if info, err := fs.Stat(files, name); err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		serve(name).ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /api/payment-return", func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept"), "text/html") {
			api.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		if id := r.URL.Query().Get("order_id"); value.ValidID(id) {
			query := url.Values{"order_id": {id}}
			http.Redirect(w, r, "/payment-result.html?"+query.Encode(), http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/orders.html", http.StatusSeeOther)
	})
	mux.Handle("/", api)
	return mux, nil
}
