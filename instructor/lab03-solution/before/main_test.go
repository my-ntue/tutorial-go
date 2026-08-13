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
