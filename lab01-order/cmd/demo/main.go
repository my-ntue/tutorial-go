package main

import (
	"context"
	"fmt"
	"go-refactoring-workshop/lab01-order/infrastructure"
	"go-refactoring-workshop/lab01-order/order"
)

func main() {
	ctx := context.Background()
	repo := infrastructure.NewMemoryOrderRepository()
	notifier := infrastructure.NewConsoleNotification()
	logger := infrastructure.NewAuditLogger()

	policies := map[string]order.DiscountPolicy{
		"normal" : order.DiscountPolicyFunc(func(subtotal int) int {
			return 0
		}),
		"vip" : order.DiscountPolicyFunc(func(subtotal int) int {
			rate := 10
			if subtotal >= 5000 {
				rate = 15
			}
			return subtotal * rate / 100
		}),
		"student" : order.DiscountPolicyFunc(func(subtotal int) int {
			return subtotal * 5 / 100
		}),
		"premium" : order.DiscountPolicyFunc(func(subtotal int) int{
			return subtotal * 15 / 100
		}),
	}

	s := order.NewOrderServiceImpl(
		repo,
		notifier,
		logger,
		policies,
	)

	items := []order.OrderItem{
		{ProductID: "PROD-01", Name: "Mechanical Keyboard", Price: 1500, Quantity: 1},
		{ProductID: "PROD-02", Name: "Gaming Mouse", Price: 600, Quantity: 1},
	}

	o, err := s.CreateOrder(ctx, "ORD-2026", "CUST-99", "vip", items)
	if err != nil {
		fmt.Printf("Error creating order: %v\n", err)
		return
	}

	fmt.Printf("\n--- Order Created Successfully ---\n")
	fmt.Printf("Order ID:      %s\n", o.GetID())
	fmt.Printf("Customer Type: %s\n", o.GetCustomerType())
	fmt.Printf("Subtotal:      %d\n", o.GetSubtotal())
	fmt.Printf("Discount:      %d\n", o.GetDiscount())
	fmt.Printf("Shipping Fee:  %d\n", o.GetShippingFee())
	fmt.Printf("Total:         %d\n", o.GetTotal())
	fmt.Printf("Status:        %s\n", o.GetStatus())
}
