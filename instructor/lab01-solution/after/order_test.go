package main

import (
	"context"
	"errors"
	"go-refactoring-workshop/instructor/lab01-solution/after/infrastructure"
	"go-refactoring-workshop/instructor/lab01-solution/after/order"
	"testing"
)

type TestRepositoryAdapter struct {
	repo *infrastructure.MemoryOrderRepository
}

func (a *TestRepositoryAdapter) Save(ctx context.Context, o *order.Order) error {
	return a.repo.Save(ctx, o.ID, o.CustomerID, o.CustomerType, o.Subtotal, o.Discount, o.ShippingFee, o.Total, o.Status)
}

func TestOrderService_CreateOrder(t *testing.T) {
	// Setup strategies/policies including new Premium customer requirements
	policies := map[string]order.DiscountPolicy{
		"normal": order.DiscountPolicyFunc(func(subtotal int) int {
			return 0
		}),
		"vip": order.DiscountPolicyFunc(func(subtotal int) int {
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
			return subtotal * 15 / 100
		}),
	}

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
			name:         "vip customer - 10% discount & free shipping (Subtotal < 5000)",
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
			name:         "vip customer - 15% discount (subtotal >= 5000) & free shipping",
			orderID:      "ORD-02-LARGE",
			customerID:   "CUST-02",
			customerType: "vip",
			items: []order.OrderItem{
				{ProductID: "P1", Name: "Item 1", Price: 2500, Quantity: 2},
			},
			wantErr:      nil,
			wantSubtotal: 5000,
			wantDiscount: 750,
			wantShipping: 0,
			wantTotal:    4250,
		},
		{
			name:         "premium customer - 15% discount (New Requirement)",
			orderID:      "ORD-PREMIUM",
			customerID:   "CUST-09",
			customerType: "premium",
			items: []order.OrderItem{
				{ProductID: "P1", Name: "Item 1", Price: 1000, Quantity: 2},
			},
			wantErr:      nil,
			wantSubtotal: 2000,
			wantDiscount: 300, // 15% of 2000
			wantShipping: 0,
			wantTotal:    1700,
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			memRepo := infrastructure.NewMemoryOrderRepository()
			repoAdapter := &TestRepositoryAdapter{repo: memRepo}
			notifier := infrastructure.NewConsoleNotification()
			logger := infrastructure.NewAuditLogger()

			s := order.NewOrderService(repoAdapter, notifier, logger, policies)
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

			if o.Subtotal != tt.wantSubtotal {
				t.Errorf("Subtotal = %d, want %d", o.Subtotal, tt.wantSubtotal)
			}
			if o.Discount != tt.wantDiscount {
				t.Errorf("Discount = %d, want %d", o.Discount, tt.wantDiscount)
			}
			if o.ShippingFee != tt.wantShipping {
				t.Errorf("ShippingFee = %d, want %d", o.ShippingFee, tt.wantShipping)
			}
			if o.Total != tt.wantTotal {
				t.Errorf("Total = %d, want %d", o.Total, tt.wantTotal)
			}

			// Validate database persistence
			savedVal, repoErr := memRepo.FindByID(context.Background(), tt.orderID)
			if repoErr != nil {
				t.Fatalf("saved order not found in repo: %v", repoErr)
			}
			if savedVal.ID != tt.orderID {
				t.Errorf("saved order ID match failed: got %s, want %s", savedVal.ID, tt.orderID)
			}
		})
	}
}
