package notification

import (
	"context"
	"fmt"
	"time"
)

// LoggingDecorator 紀錄發送通知耗時的裝飾者 (Decorator Pattern)
type LoggingDecorator struct {
	next Sender
}

func NewLoggingDecorator(next Sender) *LoggingDecorator {
	return &LoggingDecorator{next: next}
}

func (d *LoggingDecorator) Send(ctx context.Context, recipient string, msg string) error {
	started := time.Now()
	fmt.Printf("[INFO] 開始傳送通知至 %s\n", recipient)
	err := d.next.Send(ctx, recipient, msg)
	fmt.Printf("[INFO] 傳送完成，耗時 %v\n", time.Since(started))
	return err
}

// MetricsDecorator 累加發送監控計數的裝飾者 (Decorator Pattern)
type MetricsDecorator struct {
	next    Sender
	channel string
	metrics MetricsCollector
}

type MetricsCollector interface {
	Increment(key string)
}

func NewMetricsDecorator(next Sender, channel string, metrics MetricsCollector) *MetricsDecorator {
	return &MetricsDecorator{
		next:    next,
		channel: channel,
		metrics: metrics,
	}
}

func (d *MetricsDecorator) Send(ctx context.Context, recipient string, msg string) error {
	d.metrics.Increment("notification.sent." + d.channel)
	err := d.next.Send(ctx, recipient, msg)
	if err != nil {
		d.metrics.Increment("notification.failed." + d.channel)
	}
	return err
}

// RetryDecorator 處理網路異常自動重試的裝飾者 (Decorator Pattern)
type RetryDecorator struct {
	next     Sender
	attempts int
}

func NewRetryDecorator(next Sender, attempts int) *RetryDecorator {
	return &RetryDecorator{
		next:     next,
		attempts: attempts,
	}
}

func (d *RetryDecorator) Send(ctx context.Context, recipient string, msg string) error {
	var err error
	for attempt := 0; attempt < d.attempts; attempt++ {
		err = d.next.Send(ctx, recipient, msg)
		if err == nil {
			return nil
		}
		fmt.Printf("[WARN] 第 %d 次重試失敗: %v\n", attempt+1, err)
	}
	return err
}

// AuditDecorator 負責在控制台印出稽核追蹤的裝飾者 (Decorator Pattern)
type AuditDecorator struct {
	next    Sender
	channel string
}

func NewAuditDecorator(next Sender, channel string) *AuditDecorator {
	return &AuditDecorator{next: next, channel: channel}
}

func (d *AuditDecorator) Send(ctx context.Context, recipient string, msg string) error {
	err := d.next.Send(ctx, recipient, msg)
	if err == nil {
		fmt.Printf("[AUDIT] 稽核: 已成功透過 %s 管道發送通知至 %s\n", d.channel, recipient)
	}
	return err
}
