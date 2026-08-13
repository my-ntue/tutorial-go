package main

import (
	"context"
	"go-refactoring-workshop/instructor/lab03-solution/after/client"
	"go-refactoring-workshop/instructor/lab03-solution/after/payment"
	"go-refactoring-workshop/instructor/lab03-solution/after/repository"
	"testing"
)

func TestPaymentService_CreatePayment_V2(t *testing.T) {
	repo := repository.NewMemoryPaymentRepository()
	storeAdapter := &StoreAdapter{repo: repo}
	logger := &ConsoleLogger{}
	metrics := &InMemoryMetrics{counts: make(map[string]int)}

	// 1. Initialize Adapters
	ccAdapter := &CreditCardAdapter{sdk: &client.CreditCardClient{}}
	bankAdapter := &BankTransferAdapter{sdk: &client.BankClient{}}
	lpAdapter := &LinePayAdapter{sdk: &client.LinePayClient{}}

	// 2. Wrap using Decorators (OCP Cross-cutting concerns configuration)
	// Credit Card: Retry(3) + Logging + Metrics
	decoratedCC := payment.NewLoggingDecorator(
		payment.NewMetricsDecorator(
			payment.NewRetryDecorator(ccAdapter, 3),
			"credit_card", metrics,
		),
		logger,
	)

	// Bank Transfer: NO Retry + Logging + Metrics
	decoratedBank := payment.NewLoggingDecorator(
		payment.NewMetricsDecorator(
			bankAdapter,
			"bank_transfer", metrics,
		),
		logger,
	)

	// LINE Pay: Retry(3) + Logging + Metrics
	decoratedLP := payment.NewLoggingDecorator(
		payment.NewMetricsDecorator(
			payment.NewRetryDecorator(lpAdapter, 3),
			"line_pay", metrics,
		),
		logger,
	)

	methods := map[string]payment.PaymentMethod{
		"credit_card":   decoratedCC,
		"bank_transfer": decoratedBank,
		"line_pay":      decoratedLP,
	}

	s := payment.NewPaymentService(storeAdapter, methods)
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
			name: "LINE Pay success (New Requirement)",
			req: payment.CreatePaymentRequest{
				Amount:     8000,
				Method:     "line_pay",
				CustomerID: "CUST-003",
			},
			wantErr:    false,
			wantStatus: "success",
		},
		{
			name: "Credit Card amount exceeds limit (> 200k) - fails validation",
			req: payment.CreatePaymentRequest{
				Amount:     250000,
				Method:     "credit_card",
				CustomerID: "CUST-001",
			},
			wantErr: true,
		},
		{
			name: "Bank Transfer amount exceeds limit (> 500k) - fails validation",
			req: payment.CreatePaymentRequest{
				Amount:     600000,
				Method:     "bank_transfer",
				CustomerID: "CUST-002",
			},
			wantErr: true,
		},
		{
			name: "LINE Pay amount exceeds limit (> 100k) - fails validation",
			req: payment.CreatePaymentRequest{
				Amount:     120000,
				Method:     "line_pay",
				CustomerID: "CUST-003",
			},
			wantErr: true,
		},
		{
			name: "Zero amount - fails validation",
			req: payment.CreatePaymentRequest{
				Amount:     0,
				Method:     "credit_card",
				CustomerID: "CUST-001",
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

				// Verify metrics tracked
				initKey := "payment.initiated." + tt.req.Method
				if metrics.counts[initKey] == 0 {
					t.Errorf("expected metric key %s to be tracked", initKey)
				}
			}
		})
	}
}
