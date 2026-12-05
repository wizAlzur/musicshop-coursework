package rest

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"musicshop/internal/platform/fault"
)

func decode(w http.ResponseWriter, r *http.Request, v any) error {
	t, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || t != "application/json" {
		return fault.New("invalid_argument", "Content-Type must be application/json")
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err = d.Decode(v); err != nil {
		return fault.New("invalid_argument", "invalid JSON body or unknown field")
	}
	var extra any
	if err = d.Decode(&extra); !errors.Is(err, io.EOF) {
		return fault.New("invalid_argument", "only one JSON object is allowed")
	}
	return nil
}
