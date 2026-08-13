package payment

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"go-refactoring-workshop/instructor/lab03-solution/before/client"
	"go-refactoring-workshop/instructor/lab03-solution/before/repository"
)

type CreatePaymentRequest struct {
	Amount     int    `json:"amount"`
	Method     string `json:"method"`
	CustomerID string `json:"customer_id"`
}

type CreatePaymentResponse struct {
	PaymentID string `json:"payment_id"`
	Status    string `json:"status"`
}

type PaymentService struct {
	ccClient   *client.CreditCardClient
	bankClient *client.BankClient
	repo       *repository.MemoryPaymentRepository
}

func NewPaymentService(repo *repository.MemoryPaymentRepository) *PaymentService {
	return &PaymentService{
		ccClient:   &client.CreditCardClient{},
		bankClient: &client.BankClient{},
		repo:       repo,
	}
}

func (s *PaymentService) CreatePayment(
	ctx context.Context,
	req CreatePaymentRequest,
) (*CreatePaymentResponse, error) {

	// 1. Validation
	if req.CustomerID == "" {
		return nil, errors.New("customer ID is required")
	}

	if req.Method != "credit_card" && req.Method != "bank_transfer" {
		return nil, fmt.Errorf("unsupported payment method: %s", req.Method)
	}

	rand.Seed(time.Now().UnixNano())
	paymentID := fmt.Sprintf("PAY-%d", rand.Intn(1000000))

	var providerID string
	var err error

	// 2. Core dispatch based on payment method
	switch req.Method {
	case "credit_card":
		// Charge credit card
		fmt.Printf("[LOG] Processing credit card payment for customer %s, amount: %d\n", req.CustomerID, req.Amount)
		providerID, err = s.ccClient.Charge("default_token", req.Amount)

	case "bank_transfer":
		// Direct transfer
		fmt.Printf("[LOG] Processing bank transfer payment for customer %s, amount: %d\n", req.CustomerID, req.Amount)
		providerID, err = s.bankClient.CreateTransfer("BANK-ACCT-9988", int64(req.Amount), "Order Payment")
	}

	status := "success"
	if err != nil {
		status = "failed"
	}

	// 3. Save to repository
	record := &repository.PaymentRecord{
		ID:         paymentID,
		CustomerID: req.CustomerID,
		Amount:     req.Amount,
		Method:     req.Method,
		Status:     status,
		ProviderID: providerID,
	}

	repoErr := s.repo.Save(ctx, record)
	if repoErr != nil {
		return nil, fmt.Errorf("failed to save payment record: %v", repoErr)
	}

	// 4. Handle SDK error mapping
	if err != nil {
		return nil, fmt.Errorf("provider execution failed: %w", err)
	}

	return &CreatePaymentResponse{
		PaymentID: paymentID,
		Status:    status,
	}, nil
}
