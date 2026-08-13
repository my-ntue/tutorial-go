package main

import (
	"context"
	"testing"
)

func TestOrderService_CreateOrder(t *testing.T) {
	tests := []struct {
		name          string
		id            string
		customerType  string
		items         []Item
		wantErr       bool
		expectedTotal float64
	}{
		{
			name:         "Normal customer - no discount",
			id:           "ORD-TEST-001",
			customerType: "normal",
			items: []Item{
				{Name: "Book", Price: 100.0, Qty: 2},
			},
			wantErr:       false,
			expectedTotal: 200.0,
		},
		{
			name:         "VIP customer - 20% discount",
			id:           "ORD-TEST-002",
			customerType: "vip",
			items: []Item{
				{Name: "Book", Price: 100.0, Qty: 2},
			},
			wantErr:       false,
			expectedTotal: 160.0,
		},
		{
			name:         "Student customer - 10% discount",
			id:           "ORD-TEST-003",
			customerType: "student",
			items: []Item{
				{Name: "Book", Price: 100.0, Qty: 2},
			},
			wantErr:       false,
			expectedTotal: 180.0,
		},
		{
			name:         "Empty items - should fail",
			id:           "ORD-TEST-004",
			customerType: "normal",
			items:        []Item{},
			wantErr:      true,
		},
		{
			name:         "Empty order ID - should fail",
			id:           "",
			customerType: "normal",
			items: []Item{
				{Name: "Book", Price: 100.0, Qty: 1},
			},
			wantErr: true,
		},
		{
			name:         "Unknown customer type - should fail",
			id:           "ORD-TEST-005",
			customerType: "ghost",
			items: []Item{
				{Name: "Book", Price: 100.0, Qty: 1},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewMemoryRepository()
			notifier := &ConsoleNotifier{}
			strategies := map[string]DiscountStrategy{
				"normal":  &NormalDiscount{},
				"vip":     &VIPDiscount{},
				"student": &StudentDiscount{},
			}
			s := NewOrderService(repo, notifier, strategies)

			o, err := s.CreateOrder(context.Background(), tt.id, tt.customerType, tt.items)
			if (err != nil) != tt.wantErr {
				t.Fatalf("CreateOrder() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				if o.TotalPrice != tt.expectedTotal {
					t.Errorf("expected total %.2f, got %.2f", tt.expectedTotal, o.TotalPrice)
				}
			}
		})
	}
}
