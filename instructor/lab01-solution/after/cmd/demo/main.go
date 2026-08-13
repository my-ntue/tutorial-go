package main

import (
	"context"
	"fmt"
	"go-refactoring-workshop/instructor/lab01-solution/after/infrastructure"
	"go-refactoring-workshop/instructor/lab01-solution/after/order"
)

// RepositoryAdapter converts the clean domain Save call into the infrastructure's Save call.
type RepositoryAdapter struct {
	repo *infrastructure.MemoryOrderRepository
}

func (a *RepositoryAdapter) Save(ctx context.Context, o *order.Order) error {
	return a.repo.Save(ctx, o.ID, o.CustomerID, o.CustomerType, o.Subtotal, o.Discount, o.ShippingFee, o.Total, o.Status)
}

func main() {
	ctx := context.Background()

	// 1. Initialize infrastructure
	memRepo := infrastructure.NewMemoryOrderRepository()
	notifier := infrastructure.NewConsoleNotification()
	logger := infrastructure.NewAuditLogger()

	// 2. Define OCP-compliant Discount Policies (Strategy Pattern / Functions)
	policies := map[string]order.DiscountPolicy{
		"normal": order.DiscountPolicyFunc(func(subtotal int) int {
			return 0
		}),
		"vip": order.DiscountPolicyFunc(func(subtotal int) int {
			// VIP: 10% discount + additional 5% discount if subtotal >= 5000
			base := subtotal / 10
			if subtotal >= 5000 {
				base += subtotal * 5 / 100
			}
			return base
		}),
		"student": order.DiscountPolicyFunc(func(subtotal int) int {
			return subtotal * 5 / 100
		}),
		"premium": order.DiscountPolicyFunc(func(subtotal int) int {
			// New requirement: Premium customer receives 15% discount
			return subtotal * 15 / 100
		}),
	}

	// 3. Dependency Injection (DIP)
	repoAdapter := &RepositoryAdapter{repo: memRepo}
	s := order.NewOrderService(repoAdapter, notifier, logger, policies)

	items := []order.OrderItem{
		{ProductID: "PROD-01", Name: "Mechanical Keyboard", Price: 3000, Quantity: 2}, // Subtotal: 6000
	}

	o, err := s.CreateOrder(ctx, "ORD-2026-VIP", "CUST-VIP", "vip", items)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("\n--- [SOLUTION] VIP Order Created (Subtotal >= 5000) ---\n")
	fmt.Printf("Total: %d (Discount: %d, Shipping: %d)\n", o.Total, o.Discount, o.ShippingFee)
}
