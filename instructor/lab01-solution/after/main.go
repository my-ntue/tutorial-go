package main

import (
	"context"
	"errors"
	"fmt"
)

// Consumer-defined small interface for DB saving (ISP violation resolved, only what is needed)
type OrderSaver interface {
	SaveOrder(ctx context.Context, order *Order) error
}

// Consumer-defined small interface for Notification
type Notifier interface {
	Notify(ctx context.Context, order *Order) error
}

// DiscountStrategy represents OCP compliant abstraction
type DiscountStrategy interface {
	Calculate(subTotal float64) float64
}

// Concrete Discount Strategies
type NormalDiscount struct{}

func (d *NormalDiscount) Calculate(subTotal float64) float64 {
	return subTotal
}

type VIPDiscount struct{}

func (d *VIPDiscount) Calculate(subTotal float64) float64 {
	return subTotal * 0.8
}

type StudentDiscount struct{}

func (d *StudentDiscount) Calculate(subTotal float64) float64 {
	return subTotal * 0.9
}

// Domain Model (No unnecessary getters and setters, exported fields or struct encapsulation depending on DDD goals)
type Order struct {
	ID           string
	CustomerType string
	Items        []Item
	TotalPrice   float64
}

type Item struct {
	Name  string
	Price float64
	Qty   int
}

// OrderService complies with SOLID and Idiomatic Go.
// Concrete dependency injection via constructor (DIP), single responsibility (SRP), OCP discount strategies.
type OrderService struct {
	db                 OrderSaver
	notifier           Notifier
	discountStrategies map[string]DiscountStrategy
}

// NewOrderService returns a concrete pointer to OrderService (Idiomatic Go) and accepts interfaces (DIP)
func NewOrderService(db OrderSaver, notifier Notifier, strategies map[string]DiscountStrategy) *OrderService {
	return &OrderService{
		db:                 db,
		notifier:           notifier,
		discountStrategies: strategies,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, id string, customerType string, items []Item) (*Order, error) {
	// 1. Validation
	if id == "" {
		return nil, errors.New("validation failed: order ID is required")
	}
	if len(items) == 0 {
		return nil, errors.New("validation failed: items cannot be empty")
	}

	var subTotal float64
	for _, item := range items {
		if item.Price < 0 {
			return nil, errors.New("invalid item price")
		}
		subTotal += item.Price * float64(item.Qty)
	}

	// 2. Resolve strategy (OCP)
	strategy, ok := s.discountStrategies[customerType]
	if !ok {
		return nil, fmt.Errorf("unknown customer type: %s", customerType)
	}
	finalPrice := strategy.Calculate(subTotal)

	order := &Order{
		ID:           id,
		CustomerType: customerType,
		Items:        items,
		TotalPrice:   finalPrice,
	}

	// 3. Save (DIP & ISP)
	if err := s.db.SaveOrder(ctx, order); err != nil {
		// Idiomatic error wrapping
		return nil, fmt.Errorf("failed to save order: %w", err)
	}

	// 4. Notify
	if err := s.notifier.Notify(ctx, order); err != nil {
		// Log and continue, or fail depending on business requirement.
		// For consistency with before, we print notifications.
	}

	return order, nil
}

// Concrete Implementations of infrastructure details

type MemoryRepository struct {
	db map[string]*Order
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		db: make(map[string]*Order),
	}
}

func (r *MemoryRepository) SaveOrder(ctx context.Context, order *Order) error {
	r.db[order.ID] = order
	return nil
}

type ConsoleNotifier struct{}

func (n *ConsoleNotifier) Notify(ctx context.Context, order *Order) error {
	fmt.Printf("[NOTIFICATION] Order %s created. Total Price: %.2f\n", order.ID, order.TotalPrice)
	return nil
}

func main() {
	ctx := context.Background()

	repo := NewMemoryRepository()
	notifier := &ConsoleNotifier{}
	strategies := map[string]DiscountStrategy{
		"normal":  &NormalDiscount{},
		"vip":     &VIPDiscount{},
		"student": &StudentDiscount{},
	}

	service := NewOrderService(repo, notifier, strategies)

	items := []Item{
		{Name: "Go Programming Book", Price: 50.0, Qty: 2},
		{Name: "Gopher Toy", Price: 20.0, Qty: 1},
	}

	o1, err := service.CreateOrder(ctx, "ORD-001", "normal", items)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("[LOG] Order %s saved successfully\n", o1.ID)
	fmt.Printf("Created Normal Order %s, Total: %.2f\n", o1.ID, o1.TotalPrice)

	o2, err := service.CreateOrder(ctx, "ORD-002", "vip", items)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("[LOG] Order %s saved successfully\n", o2.ID)
	fmt.Printf("Created VIP Order %s, Total: %.2f\n", o2.ID, o2.TotalPrice)
}
