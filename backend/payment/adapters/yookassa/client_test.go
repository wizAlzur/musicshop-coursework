package yookassa

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"musicshop/payment/core"
)

func TestProviderHTTPContractAndErrorClassification(t *testing.T) {
	mode := "success"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "shop" || pass != "secret" || r.Header.Get("Idempotence-Key") != "stable-key" || r.URL.Path != "/v3/payments" {
			t.Error("invalid provider HTTP contract")
		}
		var body struct {
			Amount       amount
			Capture      bool
			Confirmation struct {
				Type      string `json:"type"`
				ReturnURL string `json:"return_url"`
			}
			Metadata map[string]string
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body.Amount.Value != "123.01" || body.Amount.Currency != "RUB" || !body.Capture || body.Metadata["order_id"] != "order" || body.Confirmation.Type != "redirect" || body.Confirmation.ReturnURL != "https://shop.test/return" {
			t.Error("wrong payment body")
		}
		w.Header().Set("Content-Type", "application/json")
		if mode == "ambiguous" {
			w.WriteHeader(500)
			_, _ = w.Write([]byte(`{"type":"error","code":"invalid_request"}`))
			return
		}
		if mode == "rejected" {
			w.WriteHeader(400)
			_, _ = w.Write([]byte(`{"type":"error","code":"invalid_request"}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "p1", "status": "pending", "amount": amount{"123.01", "RUB"}, "test": true, "metadata": map[string]string{"order_id": "order"}, "confirmation": map[string]string{"confirmation_url": "https://pay.test/1"}})
	}))
	defer server.Close()
	client, err := New(server.URL+"/v3", "shop", "secret")
	if err != nil {
		t.Fatal(err)
	}
	input := core.ProviderRequest{OrderID: "order", AmountMinor: 12301, Currency: "RUB", IdempotencyKey: "stable-key", ReturnURL: "https://shop.test/return"}
	result, err := client.Create(context.Background(), input)
	if err != nil || result.AmountMinor != 12301 {
		t.Fatal(result, err)
	}
	for _, v := range []struct {
		mode       string
		definitive bool
	}{{"ambiguous", false}, {"rejected", true}} {
		mode = v.mode
		_, err = client.Create(context.Background(), input)
		var pe *core.ProviderError
		if !errors.As(err, &pe) || pe.Definitive != v.definitive {
			t.Fatal("incorrect error classification", err)
		}
	}
}

func TestAmountConversionHasNoRoundingOrOverflow(t *testing.T) {
	for _, v := range []struct {
		text string
		want int64
	}{{"0.01", 1}, {"123.45", 12345}, {"99900000000000.00", 9990000000000000}, {"92233720368547758.07", math.MaxInt64}} {
		got, err := parseAmount(v.text)
		if err != nil || got != v.want {
			t.Fatalf("%s: %d %v", v.text, got, err)
		}
	}
	for _, v := range []string{"1.001", "-0.01", "1.-1", "+1.00", ".01", "1e2.00", "92233720368547758.08", "99999999999999999999999.00"} {
		if _, err := parseAmount(v); err == nil {
			t.Fatal("accepted invalid amount", v)
		}
	}
}
