package main

import (
	"context"
	"errors"
	"fmt"
)

// Java-style interface name (violating Idiomatic Go naming conventions)
type IOrderRepository interface {
	Create(ctx context.Context, order *Order) error
	Update(ctx context.Context, order *Order) error
	Delete(ctx context.Context, id string) error
	Find(ctx context.Context, id string) (*Order, error)
	FindAll(ctx context.Context) ([]*Order, error)
	Export(ctx context.Context, format string) ([]byte, error)
	Count(ctx context.Context) (int, error)
}

// Java-style implementation naming
type OrderRepositoryImpl struct {
	db map[string]*Order
}

func NewOrderRepositoryImpl() *OrderRepositoryImpl {
	return &OrderRepositoryImpl{
		db: make(map[string]*Order),
	}
}

func (r *OrderRepositoryImpl) Create(ctx context.Context, order *Order) error {
	r.db[order.GetID()] = order
	return nil
}

func (r *OrderRepositoryImpl) Update(ctx context.Context, order *Order) error {
	r.db[order.GetID()] = order
	return nil
}

func (r *OrderRepositoryImpl) Delete(ctx context.Context, id string) error {
	delete(r.db, id)
	return nil
}

func (r *OrderRepositoryImpl) Find(ctx context.Context, id string) (*Order, error) {
	o, ok := r.db[id]
	if !ok {
		return nil, errors.New("order not found")
	}
	return o, nil
}

func (r *OrderRepositoryImpl) FindAll(ctx context.Context) ([]*Order, error) {
	var list []*Order
	for _, o := range r.db {
		list = append(list, o)
	}
	return list, nil
}

func (r *OrderRepositoryImpl) Export(ctx context.Context, format string) ([]byte, error) {
	// Not used in OrderService but forced by interface
	return []byte("csv data"), nil
}

func (r *OrderRepositoryImpl) Count(ctx context.Context) (int, error) {
	// Not used in OrderService but forced by interface
	return len(r.db), nil
}

type Order struct {
	id           string
	customerType string
	items        []Item
	totalPrice   float64
}

// Unnecessary getters and setters
func (o *Order) GetID() string {
	return o.id
}

func (o *Order) SetID(id string) {
	o.id = id
}

func (o *Order) GetCustomerType() string {
	return o.customerType
}

func (o *Order) SetCustomerType(t string) {
	o.customerType = t
}

func (o *Order) GetItems() []Item {
	return o.items
}

func (o *Order) SetItems(items []Item) {
	o.items = items
}

func (o *Order) GetTotalPrice() float64 {
	return o.totalPrice
}

func (o *Order) SetTotalPrice(p float64) {
	o.totalPrice = p
}

type Item struct {
	Name  string
	Price float64
	Qty   int
}

type IOrderService interface {
	CreateOrder(ctx context.Context, id string, customerType string, items []Item) (*Order, error)
}

// OrderServiceImpl violates SRP, OCP, DIP and Idiomatic Go naming.
// It directly couples with a concrete repository creation.
type OrderServiceImpl struct {
	repo IOrderRepository // Still violates DIP in implementation instantiation via factory method / direct instantiation in constructors.
}

func NewOrderServiceImpl() *OrderServiceImpl {
	// Violation of DIP: Concrete instantiation here
	return &OrderServiceImpl{
		repo: NewOrderRepositoryImpl(),
	}
}

func (s *OrderServiceImpl) CreateOrder(ctx context.Context, id string, customerType string, items []Item) (*Order, error) {
	// 1. Validation
	if id == "" {
		return nil, errors.New("validation failed: order ID is required")
	}
	if len(items) == 0 {
		return nil, errors.New("validation failed: items cannot be empty")
	}

	order := &Order{
		id:           id,
		customerType: customerType,
		items:        items,
	}

	// 2. Price calculation & Discount logic (Violation of SRP & OCP)
	var subTotal float64
	for _, item := range items {
		if item.Price < 0 {
			return nil, errors.New("invalid item price")
		}
		subTotal += item.Price * float64(item.Qty)
	}

	// Discount strategy hardcoded (OCP violation)
	var finalPrice float64
	switch customerType {
	case "normal":
		finalPrice = subTotal
	case "vip":
		finalPrice = subTotal * 0.8 // 20% discount
	case "student":
		finalPrice = subTotal * 0.9 // 10% discount
	default:
		return nil, fmt.Errorf("unknown customer type: %s", customerType)
	}
	order.SetTotalPrice(finalPrice)

	// 3. Database Persistence
	err := s.repo.Create(ctx, order)
	if err != nil {
		// Poor error wrapping (Not using %w)
		return nil, errors.New("database error: " + err.Error())
	}

	// 4. Notification (Direct side effect/hardcoded simulation)
	fmt.Printf("[NOTIFICATION] Order %s created. Total Price: %.2f\n", order.GetID(), order.GetTotalPrice())

	// 5. Logging (Direct stdout write)
	fmt.Printf("[LOG] Order %s saved successfully\n", order.GetID())

	return order, nil
}

func main() {
	ctx := context.Background()
	service := NewOrderServiceImpl()

	items := []Item{
		{Name: "Go Programming Book", Price: 50.0, Qty: 2},
		{Name: "Gopher Toy", Price: 20.0, Qty: 1},
	}

	// Normal customer
	o1, err := service.CreateOrder(ctx, "ORD-001", "normal", items)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Created Normal Order %s, Total: %.2f\n", o1.GetID(), o1.GetTotalPrice())

	// VIP customer
	o2, err := service.CreateOrder(ctx, "ORD-002", "vip", items)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Created VIP Order %s, Total: %.2f\n", o2.GetID(), o2.GetTotalPrice())
}
