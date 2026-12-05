package core

import (
	"context"
	"encoding/json"
	"net/url"
	"sort"
	"strings"
	"unicode/utf8"

	"musicshop/internal/platform/fault"
	"musicshop/internal/platform/value"
)

type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }
func (s *Service) List(ctx context.Context, q string, limit, offset int) (ProductPage, error) {
	if limit == 0 {
		limit = 20
	}
	if limit < 1 || limit > 100 || offset < 0 || offset > 100000 || utf8.RuneCountInString(q) > 200 {
		return ProductPage{}, fault.New("invalid_argument", "invalid search or pagination parameters")
	}
	return s.store.List(ctx, strings.TrimSpace(q), limit, offset)
}
func (s *Service) Get(ctx context.Context, id string) (Product, error) {
	if !value.ValidID(id) {
		return Product{}, fault.New("invalid_argument", "invalid product id")
	}
	return s.store.Get(ctx, id)
}
func (s *Service) GetMany(ctx context.Context, ids []string) ([]Product, error) {
	if len(ids) > 100 {
		return nil, fault.New("invalid_argument", "at most 100 products per request")
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if !value.ValidID(id) || seen[id] {
			return nil, fault.New("invalid_argument", "invalid or duplicate product id")
		}
		seen[id] = true
	}
	products, err := s.store.GetMany(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(products) != len(ids) {
		return nil, fault.New("not_found", "one or more products do not exist")
	}
	return products, nil
}
func validate(p *Product) error {
	p.Name = strings.TrimSpace(p.Name)
	if utf8.RuneCountInString(p.Name) < 1 || utf8.RuneCountInString(p.Name) > 200 || utf8.RuneCountInString(p.Description) > 10000 {
		return fault.New("invalid_argument", "invalid product name or description")
	}
	if p.PriceMinor < 1 || p.PriceMinor > value.MaxPrice || p.Stock < 0 || p.Stock > 1_000_000 {
		return fault.New("invalid_argument", "invalid product price or stock")
	}
	if p.Currency == "" {
		p.Currency = "RUB"
	}
	if p.Currency != "RUB" {
		return fault.New("invalid_argument", "only RUB is supported")
	}
	if len(p.ImageURL) > 2048 {
		return fault.New("invalid_argument", "image URL is too long")
	}
	if p.ImageURL != "" {
		u, err := url.Parse(p.ImageURL)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return fault.New("invalid_argument", "image URL must be an HTTP(S) URL")
		}
	}
	return nil
}
func (s *Service) Create(ctx context.Context, role string, p Product) (Product, error) {
	if role != "employee" {
		return Product{}, fault.New("forbidden", "employee role required")
	}
	if err := validate(&p); err != nil {
		return Product{}, err
	}
	p.ID = value.ID()
	return s.store.Create(ctx, p)
}
func (s *Service) Update(ctx context.Context, role string, p Product, version int64) (Product, error) {
	if role != "employee" {
		return Product{}, fault.New("forbidden", "employee role required")
	}
	if !value.ValidID(p.ID) || version < 1 {
		return Product{}, fault.New("invalid_argument", "product id and version are required")
	}
	if err := validate(&p); err != nil {
		return Product{}, err
	}
	return s.store.Update(ctx, p, version)
}
func (s *Service) Reserve(ctx context.Context, order string, items []Item) (Reservation, error) {
	if !value.ValidID(order) || len(items) == 0 || len(items) > 100 {
		return Reservation{}, fault.New("invalid_argument", "invalid reservation")
	}
	items = append([]Item(nil), items...)
	sort.Slice(items, func(i, j int) bool { return items[i].ProductID < items[j].ProductID })
	for i, v := range items {
		if !value.ValidID(v.ProductID) || v.Quantity < 1 || v.Quantity > value.MaxQuantity || (i > 0 && v.ProductID == items[i-1].ProductID) {
			return Reservation{}, fault.New("invalid_argument", "invalid reservation item")
		}
	}
	b, _ := json.Marshal(items)
	return s.store.Reserve(ctx, order, items, value.Hash(string(b)))
}
func (s *Service) Finalize(ctx context.Context, order, target string) (Reservation, error) {
	if !value.ValidID(order) {
		return Reservation{}, fault.New("invalid_argument", "invalid order id")
	}
	return s.store.Finalize(ctx, order, target)
}
func CanFinalize(current, target string) error {
	if target != "confirmed" && target != "released" {
		return fault.New("invalid_argument", "invalid reservation target")
	}
	if current == target || current == "reserved" || (current == "rejected" && target == "released") {
		return nil
	}
	return fault.New("conflict", "reservation is already finalized differently")
}
