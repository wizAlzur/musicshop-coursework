package yookassa

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"musicshop/payment/core"
)

type Client struct {
	base, shopID, secret string
	http                 *http.Client
}

func New(base, shopID, secret string) (*Client, error) {
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost"))) {
		return nil, fmt.Errorf("provider URL must use HTTPS")
	}
	return &Client{base: strings.TrimRight(base, "/"), shopID: shopID, secret: secret, http: &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

type amount struct {
	Value    string `json:"value"`
	Currency string `json:"currency"`
}
type response struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	Amount   amount `json:"amount"`
	Test     bool   `json:"test"`
	Metadata struct {
		OrderID string `json:"order_id"`
	} `json:"metadata"`
	Confirmation struct {
		URL string `json:"confirmation_url"`
	} `json:"confirmation"`
}

func (c *Client) Create(ctx context.Context, p core.ProviderRequest) (core.ProviderPayment, error) {
	body := map[string]any{"amount": amount{Value: fmt.Sprintf("%d.%02d", p.AmountMinor/100, p.AmountMinor%100), Currency: p.Currency}, "capture": true, "confirmation": map[string]string{"type": "redirect", "return_url": p.ReturnURL}, "description": "Order " + p.OrderID, "metadata": map[string]string{"order_id": p.OrderID}}
	b, err := json.Marshal(body)
	if err != nil {
		return core.ProviderPayment{}, err
	}
	return c.request(ctx, http.MethodPost, "/payments", p.IdempotencyKey, b)
}
func (c *Client) Get(ctx context.Context, id string) (core.ProviderPayment, error) {
	return c.request(ctx, http.MethodGet, "/payments/"+url.PathEscape(id), "", nil)
}
func (c *Client) request(ctx context.Context, method, path, key string, body []byte) (core.ProviderPayment, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, bytes.NewReader(body))
	if err != nil {
		return core.ProviderPayment{}, err
	}
	req.SetBasicAuth(c.shopID, c.secret)
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Idempotence-Key", key)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return core.ProviderPayment{}, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return core.ProviderPayment{}, err
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		var problem struct{ Type, Code string }
		_ = json.Unmarshal(data, &problem)
		definite := method == http.MethodPost && res.StatusCode == 400 && problem.Type == "error" && problem.Code == "invalid_request"
		return core.ProviderPayment{}, &core.ProviderError{Definitive: definite, Message: fmt.Sprintf("provider HTTP %d", res.StatusCode)}
	}
	var r response
	if err = json.Unmarshal(data, &r); err != nil {
		return core.ProviderPayment{}, err
	}
	minor, err := parseAmount(r.Amount.Value)
	if err != nil {
		return core.ProviderPayment{}, err
	}
	if r.Confirmation.URL != "" {
		u, e := url.Parse(r.Confirmation.URL)
		local := e == nil && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost")
		if e != nil || u.Host == "" || (u.Scheme != "https" && !(u.Scheme == "http" && local)) {
			return core.ProviderPayment{}, fmt.Errorf("invalid confirmation URL")
		}
	}
	return core.ProviderPayment{ID: r.ID, OrderID: r.Metadata.OrderID, AmountMinor: minor, Currency: r.Amount.Currency, Status: r.Status, ConfirmationURL: r.Confirmation.URL, Test: r.Test}, nil
}

func parseAmount(v string) (int64, error) {
	parts := strings.Split(v, ".")
	if len(parts) != 2 || len(parts[0]) == 0 || len(parts[0]) > 17 || len(parts[1]) != 2 {
		return 0, fmt.Errorf("invalid provider amount")
	}
	for _, part := range parts {
		for _, c := range part {
			if c < '0' || c > '9' {
				return 0, fmt.Errorf("invalid provider amount")
			}
		}
	}
	major, e1 := strconv.ParseInt(parts[0], 10, 64)
	minor, e2 := strconv.ParseInt(parts[1], 10, 64)
	if e1 != nil || e2 != nil || major > (math.MaxInt64-minor)/100 {
		return 0, fmt.Errorf("invalid provider amount")
	}
	return major*100 + minor, nil
}
