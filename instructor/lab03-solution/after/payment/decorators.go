package payment

import (
	"context"
	"fmt"
)

// LoggingDecorator wraps a PaymentMethod with logging behavior.
type LoggingDecorator struct {
	next PaymentMethod
	log  AuditLogger
}

func NewLoggingDecorator(next PaymentMethod, log AuditLogger) *LoggingDecorator {
	return &LoggingDecorator{next: next, log: log}
}

func (d *LoggingDecorator) Pay(ctx context.Context, amount int, orderID string) (string, error) {
	d.log.Log(ctx, fmt.Sprintf("Processing payment of %d for order %s", amount, orderID))
	providerID, err := d.next.Pay(ctx, amount, orderID)
	if err != nil {
		d.log.Log(ctx, fmt.Sprintf("Payment failed for order %s: %v", orderID, err))
		return "", err
	}
	d.log.Log(ctx, fmt.Sprintf("Payment success for order %s (ID: %s)", orderID, providerID))
	return providerID, nil
}

// MetricsDecorator wraps a PaymentMethod with metrics tracking.
type MetricsDecorator struct {
	next    PaymentMethod
	method  string
	tracker MetricsTracker
}

func NewMetricsDecorator(next PaymentMethod, method string, tracker MetricsTracker) *MetricsDecorator {
	return &MetricsDecorator{next: next, method: method, tracker: tracker}
}

func (d *MetricsDecorator) Pay(ctx context.Context, amount int, orderID string) (string, error) {
	d.tracker.Increment("payment.initiated." + d.method)
	providerID, err := d.next.Pay(ctx, amount, orderID)
	if err != nil {
		d.tracker.Increment("payment.failed." + d.method)
		return "", err
	}
	d.tracker.Increment("payment.success." + d.method)
	return providerID, nil
}

// RetryDecorator wraps a PaymentMethod with automatic retry logic.
type RetryDecorator struct {
	next     PaymentMethod
	attempts int
}

func NewRetryDecorator(next PaymentMethod, attempts int) *RetryDecorator {
	return &RetryDecorator{next: next, attempts: attempts}
}

func (d *RetryDecorator) Pay(ctx context.Context, amount int, orderID string) (string, error) {
	var err error
	var providerID string
	for attempt := 0; attempt < d.attempts; attempt++ {
		providerID, err = d.next.Pay(ctx, amount, orderID)
		if err == nil {
			return providerID, nil
		}
		fmt.Printf("[RETRY] Retry %d/%d for order %s: %v\n", attempt+1, d.attempts, orderID, err)
	}
	return "", err
}
