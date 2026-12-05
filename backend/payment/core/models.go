package core

import "time"

type Operation struct {
	ID, OrderID, Currency, Status, ProviderID, ConfirmationURL, IdempotencyKey, ReturnURL string
	AmountMinor                                                                           int64
	FirstAttempt                                                                          *time.Time
}
type ProviderPayment struct {
	ID, OrderID, Currency, Status, ConfirmationURL string
	AmountMinor                                    int64
	Test                                           bool
}
type ProviderRequest struct {
	OrderID, Currency, IdempotencyKey, ReturnURL string
	AmountMinor                                  int64
}
type ProviderError struct {
	Definitive bool
	Message    string
}

func (e *ProviderError) Error() string { return e.Message }
