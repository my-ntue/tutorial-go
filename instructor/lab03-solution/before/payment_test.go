package main

import (
	"context"
	"go-refactoring-workshop/instructor/lab03-solution/before/payment"
	"go-refactoring-workshop/instructor/lab03-solution/before/repository"
	"testing"
)

func TestPaymentService_CreatePayment(t *testing.T) {
	repo := repository.NewMemoryPaymentRepository()
	s := payment.NewPaymentService(repo)
	ctx := context.Background()

	tests := []struct {
		name       string
		req        payment.CreatePaymentRequest
		wantErr    bool
		wantStatus string
	}{
		{
			name: "Credit Card charge success",
			req: payment.CreatePaymentRequest{
				Amount:     1000,
				Method:     "credit_card",
				CustomerID: "CUST-001",
			},
			wantErr:    false,
			wantStatus: "success",
		},
		{
			name: "Bank Transfer success",
			req: payment.CreatePaymentRequest{
				Amount:     5000,
				Method:     "bank_transfer",
				CustomerID: "CUST-002",
			},
			wantErr:    false,
			wantStatus: "success",
		},
		{
			name: "Unsupported method error",
			req: payment.CreatePaymentRequest{
				Amount:     1000,
				Method:     "paypal",
				CustomerID: "CUST-003",
			},
			wantErr: true,
		},
		{
			name: "Missing Customer ID error",
			req: payment.CreatePaymentRequest{
				Amount:     1000,
				Method:     "credit_card",
				CustomerID: "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := s.CreatePayment(ctx, tt.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("CreatePayment() error = %v, wantErr = %v", err, tt.wantErr)
			}

			if !tt.wantErr {
				if resp.PaymentID == "" {
					t.Errorf("expected generated payment ID, got empty string")
				}
				if resp.Status != tt.wantStatus {
					t.Errorf("expected status %s, got %s", tt.wantStatus, resp.Status)
				}

				// Verify persistence
				saved, getErr := repo.Get(ctx, resp.PaymentID)
				if getErr != nil {
					t.Fatalf("failed to retrieve payment from repo: %v", getErr)
				}
				if saved.CustomerID != tt.req.CustomerID || saved.Amount != tt.req.Amount {
					t.Errorf("saved record properties mismatch")
				}
			}
		})
	}
}
