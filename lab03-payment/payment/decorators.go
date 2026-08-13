package payment

import (
	"context"
	"fmt"
)

// LoggingDecorator 處理日誌切面紀錄的裝飾者 (Decorator Pattern)
type LoggingDecorator struct {
	next PaymentMethod
	log  AuditLogger
}

func NewLoggingDecorator(next PaymentMethod, log AuditLogger) *LoggingDecorator {
	return &LoggingDecorator{next: next, log: log}
}

func (d *LoggingDecorator) Pay(ctx context.Context, amount int, orderID string) (string, error) {
	d.log.Log(ctx, fmt.Sprintf("開始處理訂單 %s 金額 %d 的金流授權...", orderID, amount))
	providerID, err := d.next.Pay(ctx, amount, orderID)
	if err != nil {
		d.log.Log(ctx, fmt.Sprintf("訂單 %s 授權失敗: %v", orderID, err))
		return "", err
	}
	d.log.Log(ctx, fmt.Sprintf("訂單 %s 授權成功 (交易憑證 ID: %s)", orderID, providerID))
	return providerID, nil
}

// MetricsDecorator 處理監控指標計數累加的裝飾者 (Decorator Pattern)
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

// RetryDecorator 處理斷線自動重試機制的裝飾者 (Decorator Pattern)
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
		fmt.Printf("[重試] 付款重試第 %d/%d 次失敗: %v\n", attempt+1, d.attempts, err)
	}
	return "", err
}
