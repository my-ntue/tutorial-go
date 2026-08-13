package notification

import (
	"context"
	"fmt"
	"time"
)

// LoggingDecorator logs sending details.
type LoggingDecorator struct {
	next Sender
}

func NewLoggingDecorator(next Sender) *LoggingDecorator {
	return &LoggingDecorator{next: next}
}

func (d *LoggingDecorator) Send(ctx context.Context, recipient string, msg string) error {
	started := time.Now()
	fmt.Printf("[INFO] Starting transmission to %s\n", recipient)
	err := d.next.Send(ctx, recipient, msg)
	fmt.Printf("[INFO] Finished transmission in %v\n", time.Since(started))
	return err
}

// MetricsDecorator tracks sent/failed metrics.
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

// RetryDecorator implements automatic retrying.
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
		fmt.Printf("[WARN] Attempt %d failed: %v\n", attempt+1, err)
	}
	return err
}

// AuditDecorator logs to audit stream (only Email and Slack require this).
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
		fmt.Printf("[AUDIT] Notification sent via %s to %s\n", d.channel, recipient)
	}
	return err
}
