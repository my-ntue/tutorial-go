package order

// OrderItem represents a line item in an order.
type OrderItem struct {
	ProductID string
	Name      string
	Price     int
	Quantity  int
}

// Order represents an e-commerce order.
type Order struct {
	id           string
	customerID   string
	customerType string
	items        []OrderItem
	subtotal     int
	discount     int
	shippingFee  int
	total        int
	status       string
}

// Getters and Setters (Java-style, violating Idiomatic Go for plain data struct representation)

func (o *Order) GetID() string {
	return o.id
}

func (o *Order) SetID(id string) {
	o.id = id
}

func (o *Order) GetCustomerID() string {
	return o.customerID
}

func (o *Order) SetCustomerID(id string) {
	o.customerID = id
}

func (o *Order) GetCustomerType() string {
	return o.customerType
}

func (o *Order) SetCustomerType(t string) {
	o.customerType = t
}

func (o *Order) GetItems() []OrderItem {
	return o.items
}

func (o *Order) SetItems(items []OrderItem) {
	o.items = items
}

func (o *Order) GetSubtotal() int {
	return o.subtotal
}

func (o *Order) SetSubtotal(s int) {
	o.subtotal = s
}

func (o *Order) GetDiscount() int {
	return o.discount
}

func (o *Order) SetDiscount(d int) {
	o.discount = d
}

func (o *Order) GetShippingFee() int {
	return o.shippingFee
}

func (o *Order) SetShippingFee(sf int) {
	o.shippingFee = sf
}

func (o *Order) GetTotal() int {
	return o.total
}

func (o *Order) SetTotal(t int) {
	o.total = t
}

func (o *Order) GetStatus() string {
	return o.status
}

func (o *Order) SetStatus(status string) {
	o.status = status
}
