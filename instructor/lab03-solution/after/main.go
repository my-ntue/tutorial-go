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

// ==========================================
// 1. Payment Method Abstraction (Strategy)
// ==========================================

type PaymentMethod interface {
	Pay(amount int) error
}

// Concrete Payment Methods

type CreditCard struct{}

func (c *CreditCard) Pay(amount int) error {
	// Credit card validation and simulation
	fmt.Printf("[Payment] Credit Card paid: %d\n", amount)
	return nil
}

type BankTransfer struct{}

func (b *BankTransfer) Pay(amount int) error {
	if amount > 500000 {
		return errors.New("bank transfer amount exceeds maximum limit of 500000")
	}
	fmt.Printf("[Payment] Bank Transfer paid: %d\n", amount)
	return nil
}

type LinePay struct{}

func (l *LinePay) Pay(amount int) error {
	if amount > 100000 {
		return errors.New("line pay amount exceeds maximum limit of 100000")
	}
	fmt.Printf("[Payment] LINE Pay paid: %d\n", amount)
	return nil
}

// ==========================================
// 2. Decorators for Cross-Cutting Concerns
// ==========================================

// AuditLogger wraps a PaymentMethod with logging behavior.
type AuditLogger struct {
	next PaymentMethod
}

func NewAuditLogger(next PaymentMethod) *AuditLogger {
	return &AuditLogger{next: next}
}

func (a *AuditLogger) Pay(amount int) error {
	fmt.Printf("[AUDIT] Starting payment processing for amount %d\n", amount)
	err := a.next.Pay(amount)
	if err != nil {
		fmt.Printf("[AUDIT] Payment failed: %v\n", err)
		return err
	}
	fmt.Printf("[AUDIT] Payment completed successfully\n")
	return nil
}

// RetryPayment wraps a PaymentMethod with retry logic.
type RetryPayment struct {
	attempts int
	next     PaymentMethod
}

func NewRetryPayment(attempts int, next PaymentMethod) *RetryPayment {
	return &RetryPayment{attempts: attempts, next: next}
}

func (r *RetryPayment) Pay(amount int) error {
	var err error
	for i := 0; i < r.attempts; i++ {
		err = r.next.Pay(amount)
		if err == nil {
			return nil
		}
		fmt.Printf("[RETRY] Retry %d/3 for payment failed\n", i+1)
	}
	return err
}

// MetricsCollector wraps a PaymentMethod with metrics gathering.
type MetricsCollector struct {
	next PaymentMethod
}

func NewMetricsCollector(next PaymentMethod) *MetricsCollector {
	return &MetricsCollector{next: next}
}

func (m *MetricsCollector) Pay(amount int) error {
	fmt.Println("[METRICS] Payment transaction initiated")
	err := m.next.Pay(amount)
	if err == nil {
		fmt.Println("[METRICS] Payment transaction count incremented")
	}
	return err
}

// ==========================================
// 3. Payment Service
// ==========================================

type PaymentService struct {
	methods map[string]PaymentMethod
}

func NewPaymentService(methods map[string]PaymentMethod) *PaymentService {
	return &PaymentService{
		methods: methods,
	}
}

func (s *PaymentService) ProcessPayment(req PaymentRequest) (*PaymentResponse, error) {
	if req.Amount <= 0 {
		return nil, errors.New("amount must be greater than 0")
	}

	method, ok := s.methods[req.Method]
	if !ok {
		return nil, errors.New("unsupported payment method")
	}

	if err := method.Pay(req.Amount); err != nil {
		return nil, err
	}

	rand.Seed(time.Now().UnixNano())
	paymentID := fmt.Sprintf("PAY-%d", rand.Intn(1000000))

	return &PaymentResponse{
		PaymentID: paymentID,
		Status:    "success",
	}, nil
}

// Global service registry or orchestration helper
var defaultService *PaymentService

func init() {
	// Decorating handlers based on requirement
	// Credit Card: Audit Log + Metrics
	creditCard := NewAuditLogger(NewMetricsCollector(&CreditCard{}))
	// Bank Transfer: Audit Log
	bankTransfer := NewAuditLogger(&BankTransfer{})
	// LINE Pay: Audit Log + Retry
	linePay := NewAuditLogger(NewRetryPayment(3, &LinePay{}))

	defaultService = NewPaymentService(map[string]PaymentMethod{
		"credit_card":   creditCard,
		"bank_transfer": bankTransfer,
		"line_pay":      linePay,
	})
}

// CreatePayment maintains backward compatibility while delegating to the new architecture.
func CreatePayment(req PaymentRequest) (*PaymentResponse, error) {
	return defaultService.ProcessPayment(req)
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
