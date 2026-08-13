package main

import (
	"context"
	"fmt"
	"go-refactoring-workshop/instructor/lab01-solution/before/order"
)

func main() {
	ctx := context.Background()
	s := order.NewOrderServiceImpl()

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
