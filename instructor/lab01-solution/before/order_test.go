package main

import (
	"context"
	"errors"
	"go-refactoring-workshop/instructor/lab01-solution/before/order"
	"testing"
)

func TestOrderService_CreateOrder(t *testing.T) {
	tests := []struct {
		name         string
		orderID      string
		customerID   string
		customerType string
		items        []order.OrderItem
		wantErr      error
		wantSubtotal int
		wantDiscount int
		wantShipping int
		wantTotal    int
	}{
		{
			name:         "normal customer - paid shipping",
			orderID:      "ORD-01",
			customerID:   "CUST-01",
			customerType: "normal",
			items: []order.OrderItem{
				{ProductID: "P1", Name: "Item 1", Price: 500, Quantity: 2},
			},
			wantErr:      nil,
			wantSubtotal: 1000,
			wantDiscount: 0,
			wantShipping: 100,
			wantTotal:    1100,
		},
		{
			name:         "vip customer - 10% discount & free shipping",
			orderID:      "ORD-02",
			customerID:   "CUST-02",
			customerType: "vip",
			items: []order.OrderItem{
				{ProductID: "P1", Name: "Item 1", Price: 1000, Quantity: 2},
			},
			wantErr:      nil,
			wantSubtotal: 2000,
			wantDiscount: 200,
			wantShipping: 0,
			wantTotal:    1800,
		},
		{
			name:         "student customer - 5% discount & free shipping",
			orderID:      "ORD-03",
			customerID:   "CUST-03",
			customerType: "student",
			items: []order.OrderItem{
				{ProductID: "P1", Name: "Item 1", Price: 1000, Quantity: 2},
			},
			wantErr:      nil,
			wantSubtotal: 2000,
			wantDiscount: 100,
			wantShipping: 0,
			wantTotal:    1900,
		},
		{
			name:         "empty items - invalid",
			orderID:      "ORD-04",
			customerID:   "CUST-04",
			customerType: "normal",
			items:        []order.OrderItem{},
			wantErr:      order.ErrItemsCannotBeEmpty,
		},
		{
			name:         "invalid customer id",
			orderID:      "ORD-05",
			customerID:   "",
			customerType: "normal",
			items: []order.OrderItem{
				{ProductID: "P1", Name: "Item 1", Price: 100, Quantity: 1},
			},
			wantErr: order.ErrInvalidCustomerID,
		},
		{
			name:         "invalid price - zero or negative",
			orderID:      "ORD-06",
			customerID:   "CUST-06",
			customerType: "normal",
			items: []order.OrderItem{
				{ProductID: "P1", Name: "Item 1", Price: 0, Quantity: 1},
			},
			wantErr: order.ErrInvalidItemPrice,
		},
		{
			name:         "invalid quantity - zero or negative",
			orderID:      "ORD-07",
			customerID:   "CUST-07",
			customerType: "normal",
			items: []order.OrderItem{
				{ProductID: "P1", Name: "Item 1", Price: 100, Quantity: -1},
			},
			wantErr: order.ErrInvalidQuantity,
		},
		{
			name:         "unsupported customer type",
			orderID:      "ORD-08",
			customerID:   "CUST-08",
			customerType: "partner",
			items: []order.OrderItem{
				{ProductID: "P1", Name: "Item 1", Price: 100, Quantity: 1},
			},
			wantErr: order.ErrUnsupportedCustomer,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := order.NewOrderServiceImpl()
			o, err := s.CreateOrder(context.Background(), tt.orderID, tt.customerID, tt.customerType, tt.items)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error: %v, got nil", tt.wantErr)
				}
				if !errors.Is(err, tt.wantErr) && err.Error() != tt.wantErr.Error() {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if o.GetSubtotal() != tt.wantSubtotal {
				t.Errorf("Subtotal = %d, want %d", o.GetSubtotal(), tt.wantSubtotal)
			}
			if o.GetDiscount() != tt.wantDiscount {
				t.Errorf("Discount = %d, want %d", o.GetDiscount(), tt.wantDiscount)
			}
			if o.GetShippingFee() != tt.wantShipping {
				t.Errorf("ShippingFee = %d, want %d", o.GetShippingFee(), tt.wantShipping)
			}
			if o.GetTotal() != tt.wantTotal {
				t.Errorf("Total = %d, want %d", o.GetTotal(), tt.wantTotal)
			}

			// Validate database persistence
			savedVal, repoErr := s.GetRepo().FindByID(context.Background(), tt.orderID)
			if repoErr != nil {
				t.Fatalf("saved order not found in repo: %v", repoErr)
			}
			savedOrder := savedVal.(*order.Order)
			if savedOrder.GetID() != tt.orderID {
				t.Errorf("saved order ID match failed: got %s, want %s", savedOrder.GetID(), tt.orderID)
			}
		})
	}
}
