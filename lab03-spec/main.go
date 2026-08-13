package main

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
)

// PaymentRequest matches the Spec API request.
type PaymentRequest struct {
	Amount int    `json:"amount"`
	Method string `json:"method"`
}

// PaymentResponse matches the Spec API response.
type PaymentResponse struct {
	PaymentID string `json:"payment_id"`
	Status    string `json:"status"`
}

// CreatePayment handles the creation of a payment.
// Initial bad design has everything tightly coupled inside a single function with flat logic.
func CreatePayment(req PaymentRequest) (*PaymentResponse, error) {
	// Initial Basic Logic
	if req.Method != "credit_card" && req.Method != "bank_transfer" {
		return nil, errors.New("unsupported payment method")
	}

	// Simulating processing
	rand.Seed(time.Now().UnixNano())
	paymentID := fmt.Sprintf("PAY-%d", rand.Intn(1000000))

	fmt.Printf("[Payment] Created %s payment of %d. ID: %s\n", req.Method, req.Amount, paymentID)

	return &PaymentResponse{
		PaymentID: paymentID,
		Status:    "success",
	}, nil
}

func main() {
	req := PaymentRequest{
		Amount: 1000,
		Method: "credit_card",
	}
	resp, err := CreatePayment(req)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Payment Success: ID=%s, Status=%s\n", resp.PaymentID, resp.Status)
}
