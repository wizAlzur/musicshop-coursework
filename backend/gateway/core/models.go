package core

import "time"

type User struct{ ID, Email, Name, Role string }
type Session struct {
	User      User
	Token     string
	ExpiresAt time.Time
}
type Product struct {
	ID, Name, Description, ImageURL, Currency       string
	PriceMinor, Stock, Reserved, Available, Version int64
}
type ProductPage struct {
	Items []Product
	Total int64
}
type CartItem struct {
	ProductID, Name                 string
	Quantity, PriceMinor, Available int64
}
type Cart struct {
	Version, TotalMinor int64
	Currency            string
	Items               []CartItem
}
type OrderItem struct {
	ProductID, Name      string
	Quantity, PriceMinor int64
}
type Order struct {
	ID, UserID, Currency, Status, PaymentID, ConfirmationURL, PaymentMessage string
	Items                                                                    []OrderItem
	TotalMinor                                                               int64
	CreatedAt                                                                time.Time
}
