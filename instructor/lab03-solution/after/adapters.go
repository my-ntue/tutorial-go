package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go-refactoring-workshop/instructor/lab03-solution/after/client"
	"go-refactoring-workshop/instructor/lab03-solution/after/payment"
	"go-refactoring-workshop/instructor/lab03-solution/after/repository"
)

// Adapters: bridge SDK APIs to payment.PaymentMethod

type CreditCardAdapter struct {
	sdk *client.CreditCardClient
}

func (a *CreditCardAdapter) Pay(ctx context.Context, amount int, orderID string) (string, error) {
	if amount <= 0 {
		return "", errors.New("amount must be greater than 0")
	}
	if amount > 200000 {
		return "", fmt.Errorf("credit card payment limit exceeded: %d > 200000", amount)
	}
	return a.sdk.Charge("cc_token_12345", amount)
}

type BankTransferAdapter struct {
	sdk *client.BankClient
}

func (a *BankTransferAdapter) Pay(ctx context.Context, amount int, orderID string) (string, error) {
	if amount <= 0 {
		return "", errors.New("amount must be greater than 0")
	}
	if amount > 500000 {
		return "", fmt.Errorf("bank transfer limit exceeded: %d > 500000", amount)
	}
	return a.sdk.CreateTransfer("acct_9988", int64(amount), fmt.Sprintf("Payment for %s", orderID))
}

type LinePayAdapter struct {
	sdk *client.LinePayClient
}

func (a *LinePayAdapter) Pay(ctx context.Context, amount int, orderID string) (string, error) {
	if amount <= 0 {
		return "", errors.New("amount must be greater than 0")
	}
	if amount > 100000 {
		return "", fmt.Errorf("line pay limit exceeded: %d > 100000", amount)
	}
	txID, code, err := a.sdk.Request(amount, "TWD", orderID)
	if err != nil {
		return "", err
	}
	if code != "0000" {
		return "", fmt.Errorf("line pay declined with return code: %s", code)
	}
	return txID, nil
}

// StoreAdapter adapts repository.MemoryPaymentRepository to payment.PaymentStore
type StoreAdapter struct {
	repo *repository.MemoryPaymentRepository
}

func (a *StoreAdapter) Save(ctx context.Context, p *payment.PaymentRecord) error {
	record := &repository.PaymentRecord{
		ID:         p.ID,
		CustomerID: p.CustomerID,
		Amount:     p.Amount,
		Method:     p.Method,
		Status:     p.Status,
		ProviderID: p.ProviderID,
	}
	return a.repo.Save(ctx, record)
}

// Simple Implementations of Cross-cutting concerns interfaces

type ConsoleLogger struct{}

func (l *ConsoleLogger) Log(ctx context.Context, msg string) {
	fmt.Printf("[AUDIT LOG] [%s] %s\n", time.Now().Format(time.RFC3339), msg)
}

type InMemoryMetrics struct {
	counts map[string]int
}

func (m *InMemoryMetrics) Increment(key string) {
	if m.counts == nil {
		m.counts = make(map[string]int)
	}
	m.counts[key]++
}
