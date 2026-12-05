package core

type Product struct {
	ID, Name, Description, ImageURL, Currency       string
	PriceMinor, Stock, Reserved, Available, Version int64
}
type Item struct {
	ProductID string `json:"product_id"`
	Quantity  int64  `json:"quantity"`
}
type Reservation struct{ OrderID, Status string }
type ProductPage struct {
	Items []Product
	Total int64
}
