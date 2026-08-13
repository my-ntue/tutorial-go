package order

// OrderItem represents a line item in an order.
type OrderItem struct {
	ProductID string
	Name      string
	Price     int
	Quantity  int
}

// Order represents an e-commerce order.
// Idiomatic Go: Fields are exposed or simple structure is preferred without unnecessary getters/setters.
type Order struct {
	ID           string
	CustomerID   string
	CustomerType string
	Items        []OrderItem
	Subtotal     int
	Discount     int
	ShippingFee  int
	Total        int
	Status       string
}
