package main

import (
	"testing"
)

func TestCreatePayment_InitialSpec(t *testing.T) {
	tests := []struct {
		name    string
		req     PaymentRequest
		wantErr bool
	}{
		{
			name: "Credit Card Payment",
			req: PaymentRequest{
				Amount: 100,
				Method: "credit_card",
			},
			wantErr: false,
		},
		{
			name: "Bank Transfer Payment",
			req: PaymentRequest{
				Amount: 500,
				Method: "bank_transfer",
			},
			wantErr: false,
		},
		{
			name: "Unsupported Method",
			req: PaymentRequest{
				Amount: 200,
				Method: "bitcoin",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := CreatePayment(tt.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreatePayment() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && (resp == nil || resp.PaymentID == "" || resp.Status != "success") {
				t.Errorf("CreatePayment() invalid response: %v", resp)
			}
		})
	}
}

func TestCreatePayment_NewSpecRequirements(t *testing.T) {
	tests := []struct {
		name    string
		req     PaymentRequest
		wantErr bool
	}{
		{
			name: "LINE Pay - Normal amount",
			req: PaymentRequest{
				Amount: 50000,
				Method: "line_pay",
			},
			wantErr: false,
		},
		{
			name: "LINE Pay - Exceeds maximum (100k)",
			req: PaymentRequest{
				Amount: 120000,
				Method: "line_pay",
			},
			wantErr: true,
		},
		{
			name: "Bank Transfer - Normal amount",
			req: PaymentRequest{
				Amount: 300000,
				Method: "bank_transfer",
			},
			wantErr: false,
		},
		{
			name: "Bank Transfer - Exceeds maximum (500k)",
			req: PaymentRequest{
				Amount: 600000,
				Method: "bank_transfer",
			},
			wantErr: true,
		},
		{
			name: "Credit Card - Any large amount allowed",
			req: PaymentRequest{
				Amount: 2000000,
				Method: "credit_card",
			},
			wantErr: false,
		},
		{
			name: "Negative Amount - validation failed",
			req: PaymentRequest{
				Amount: -100,
				Method: "credit_card",
			},
			wantErr: true,
		},
		{
			name: "Zero Amount - validation failed",
			req: PaymentRequest{
				Amount: 0,
				Method: "credit_card",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := CreatePayment(tt.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreatePayment() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && (resp == nil || resp.PaymentID == "" || resp.Status != "success") {
				t.Errorf("CreatePayment() invalid response: %v", resp)
			}
		})
	}
}
