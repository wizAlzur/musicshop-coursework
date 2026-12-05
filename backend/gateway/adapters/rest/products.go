package rest

import (
	"net/http"
	"strconv"

	"musicshop/gateway/adapters/rest/internal/respond"
	"musicshop/gateway/core"
	"musicshop/internal/platform/fault"
)

func productDTO(p core.Product) any {
	return map[string]any{"id": p.ID, "name": p.Name, "description": p.Description, "image_url": p.ImageURL, "price_minor": p.PriceMinor, "currency": p.Currency, "stock": p.Stock, "reserved": p.Reserved, "available": p.Available, "version": p.Version}
}
func (s *Server) listProducts(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	limit, offset := 20, 0
	var err error
	if q.Has("limit") {
		limit, err = strconv.Atoi(q.Get("limit"))
		if err != nil || limit < 1 || limit > 100 {
			return fault.New("invalid_argument", "limit must be between 1 and 100")
		}
	}
	if q.Has("offset") {
		offset, err = strconv.Atoi(q.Get("offset"))
		if err != nil || offset < 0 || offset > 100000 {
			return fault.New("invalid_argument", "invalid offset")
		}
	}
	v, err := s.catalog.List(r.Context(), q.Get("q"), limit, offset)
	if err != nil {
		return err
	}
	items := []any{}
	for _, p := range v.Items {
		items = append(items, productDTO(p))
	}
	respond.JSON(w, 200, map[string]any{"items": items, "total": v.Total, "limit": limit, "offset": offset})
	return nil
}
func (s *Server) getProduct(w http.ResponseWriter, r *http.Request) error {
	p, err := s.catalog.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	respond.JSON(w, 200, productDTO(p))
	return nil
}

type productInput struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	ImageURL    *string `json:"image_url"`
	PriceMinor  *int64  `json:"price_minor"`
	Currency    *string `json:"currency"`
	Stock       *int64  `json:"stock"`
	Version     *int64  `json:"version"`
}

func (input productInput) apply(p *core.Product) {
	if input.Name != nil {
		p.Name = *input.Name
	}
	if input.Description != nil {
		p.Description = *input.Description
	}
	if input.ImageURL != nil {
		p.ImageURL = *input.ImageURL
	}
	if input.PriceMinor != nil {
		p.PriceMinor = *input.PriceMinor
	}
	if input.Currency != nil {
		p.Currency = *input.Currency
	}
	if input.Stock != nil {
		p.Stock = *input.Stock
	}
}
func (s *Server) createProduct(w http.ResponseWriter, r *http.Request) error {
	var input productInput
	if err := decode(w, r, &input); err != nil {
		return err
	}
	p := core.Product{Currency: "RUB"}
	input.apply(&p)
	v, err := s.catalog.Create(r.Context(), p)
	if err != nil {
		return err
	}
	respond.JSON(w, 201, productDTO(v))
	return nil
}
func (s *Server) updateProduct(w http.ResponseWriter, r *http.Request) error {
	var input productInput
	if err := decode(w, r, &input); err != nil {
		return err
	}
	p, err := s.catalog.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	version := p.Version
	if input.Version != nil {
		version = *input.Version
	}
	input.apply(&p)
	v, err := s.catalog.Update(r.Context(), p, version)
	if err != nil {
		return err
	}
	respond.JSON(w, 200, productDTO(v))
	return nil
}
