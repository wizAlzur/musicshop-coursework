package core

import "time"

type Line struct {
	ProductID  string `json:"product_id"`
	Name       string `json:"name"`
	Quantity   int64  `json:"quantity"`
	PriceMinor int64  `json:"price_minor"`
	Available  int64  `json:"-"`
}
type Cart struct {
	Version, TotalMinor int64
	Items               []Line
	Currency            string
}
type Product struct {
	ID, Name, Currency    string
	PriceMinor, Available int64
}
type Order struct {
	ID, UserID, Currency, Status, Phase, PaymentID, ConfirmationURL, PaymentMessage string
	Items                                                                           []Line
	TotalMinor                                                                      int64
	CreatedAt                                                                       time.Time
}
type Payment struct{ ID, Status, ConfirmationURL string }

const (
	AwaitingPayment   = "pending_payment"
	ProcessingPayment = "processing_payment"
	Paid              = "paid"
	Canceled          = "canceled"
)
