package payment

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"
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
	store   PaymentStore
	methods map[string]PaymentMethod
}

func NewPaymentService(store PaymentStore, methods map[string]PaymentMethod) *PaymentService {
	return &PaymentService{
		store:   store,
		methods: methods,
	}
}

func (s *PaymentService) CreatePayment(
	ctx context.Context,
	req CreatePaymentRequest,
) (*CreatePaymentResponse, error) {

	if req.CustomerID == "" {
		return nil, errors.New("customer ID is required")
	}

	method, ok := s.methods[req.Method]
	if !ok {
		return nil, fmt.Errorf("unsupported payment method: %s", req.Method)
	}

	rand.Seed(time.Now().UnixNano())
	paymentID := fmt.Sprintf("PAY-%d", rand.Intn(1000000))

	providerID, err := method.Pay(ctx, req.Amount, paymentID)

	status := "success"
	if err != nil {
		status = "failed"
	}

	record := &PaymentRecord{
		ID:         paymentID,
		CustomerID: req.CustomerID,
		Amount:     req.Amount,
		Method:     req.Method,
		Status:     status,
		ProviderID: providerID,
	}

	saveErr := s.store.Save(ctx, record)
	if saveErr != nil {
		return nil, fmt.Errorf("failed to save payment record: %w", saveErr)
	}

	if err != nil {
		return nil, fmt.Errorf("payment execution failed: %w", err)
	}

	return &CreatePaymentResponse{
		PaymentID: paymentID,
		Status:    status,
	}, nil
}
