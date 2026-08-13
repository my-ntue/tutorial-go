package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ==========================================
// 1. Adapters for Incompatible SDK APIs
// ==========================================

// Sender defines the core abstraction (Interface approach).
type Sender interface {
	Send(ctx context.Context, target string, msg string) error
}

// Or functionally (Alternative strategy representation in Go):
type SenderFunc func(ctx context.Context, target string, msg string) error

func (f SenderFunc) Send(ctx context.Context, target string, msg string) error {
	return f(ctx, target, msg)
}

// EmailSDK
type EmailSDK struct{}

func (s *EmailSDK) SendRawEmail(to string, body string) error {
	if to == "" || body == "" {
		return errors.New("email sdk: invalid params")
	}
	fmt.Printf("[EmailSDK] Sending raw email to %s: %s\n", to, body)
	return nil
}

// EmailAdapter converts EmailSDK to Sender.
type EmailAdapter struct {
	sdk *EmailSDK
}

func NewEmailAdapter(sdk *EmailSDK) *EmailAdapter {
	return &EmailAdapter{sdk: sdk}
}

func (a *EmailAdapter) Send(ctx context.Context, target string, msg string) error {
	return a.sdk.SendRawEmail(target, msg)
}

// LineSDK
type LineSDK struct{}

func (s *LineSDK) PushMessage(userId string, content []string) error {
	if userId == "" || len(content) == 0 {
		return errors.New("line sdk: invalid params")
	}
	fmt.Printf("[LineSDK] Push message to %s: %s\n", userId, strings.Join(content, " "))
	return nil
}

// LineAdapter
type LineAdapter struct {
	sdk *LineSDK
}

func NewLineAdapter(sdk *LineSDK) *LineAdapter {
	return &LineAdapter{sdk: sdk}
}

func (a *LineAdapter) Send(ctx context.Context, target string, msg string) error {
	return a.sdk.PushMessage(target, []string{msg})
}

// DiscordSDK
type DiscordSDK struct{}

func (s *DiscordSDK) SendWebhook(webhookURL string, payload map[string]interface{}) error {
	if webhookURL == "" || payload == nil {
		return errors.New("discord sdk: invalid params")
	}
	fmt.Printf("[DiscordSDK] Send Webhook to %s, message: %s\n", webhookURL, payload["content"])
	return nil
}

// DiscordAdapter
type DiscordAdapter struct {
	sdk *DiscordSDK
}

func NewDiscordAdapter(sdk *DiscordSDK) *DiscordAdapter {
	return &DiscordAdapter{sdk: sdk}
}

func (a *DiscordAdapter) Send(ctx context.Context, target string, msg string) error {
	payload := map[string]interface{}{"content": msg}
	return a.sdk.SendWebhook(target, payload)
}

// SlackSDK Simulation (New Requirement)
type SlackSDK struct{}

func (s *SlackSDK) PostMessage(channel string, text string) error {
	if channel == "" || text == "" {
		return errors.New("slack sdk: invalid params")
	}
	fmt.Printf("[SlackSDK] Post message to channel %s: %s\n", channel, text)
	return nil
}

// SlackAdapter
type SlackAdapter struct {
	sdk *SlackSDK
}

func NewSlackAdapter(sdk *SlackSDK) *SlackAdapter {
	return &SlackAdapter{sdk: sdk}
}

func (a *SlackAdapter) Send(ctx context.Context, target string, msg string) error {
	return a.sdk.PostMessage(target, msg)
}

// ==========================================
// 2. Decorators for Cross-Cutting Concerns
// ==========================================

// LoggingDecorator wraps a Sender with logging behavior.
type LoggingDecorator struct {
	prefix string
	next   Sender
}

func NewLoggingDecorator(prefix string, next Sender) *LoggingDecorator {
	return &LoggingDecorator{prefix: prefix, next: next}
}

func (d *LoggingDecorator) Send(ctx context.Context, target string, msg string) error {
	fmt.Printf("[%s] [%s] Starting sending notification to %s\n", d.prefix, time.Now().Format(time.RFC3339), target)
	err := d.next.Send(ctx, target, msg)
	if err != nil {
		fmt.Printf("[%s] Error sending notification: %v\n", d.prefix, err)
		return err
	}
	fmt.Printf("[%s] Notification sent successfully\n", d.prefix)
	return nil
}

// RetryDecorator wraps a Sender with retry behavior.
type RetryDecorator struct {
	attempts int
	next     Sender
}

func NewRetryDecorator(attempts int, next Sender) *RetryDecorator {
	return &RetryDecorator{attempts: attempts, next: next}
}

func (d *RetryDecorator) Send(ctx context.Context, target string, msg string) error {
	var err error
	for i := 0; i < d.attempts; i++ {
		err = d.next.Send(ctx, target, msg)
		if err == nil {
			return nil
		}
		fmt.Printf("[RETRY] Failed attempt %d, retrying...\n", i+1)
	}
	return err
}

// MetricsTracker represents an interface for tracking monitoring indicators.
type MetricsTracker interface {
	Inc()
	Count() int
}

type SimpleMetricsTracker struct {
	count int
}

func (m *SimpleMetricsTracker) Inc() {
	m.count++
}

func (m *SimpleMetricsTracker) Count() int {
	return m.count
}

// MetricsDecorator wraps a Sender with metrics tracking.
type MetricsDecorator struct {
	tracker MetricsTracker
	next    Sender
}

func NewMetricsDecorator(tracker MetricsTracker, next Sender) *MetricsDecorator {
	return &MetricsDecorator{tracker: tracker, next: next}
}

func (d *MetricsDecorator) Send(ctx context.Context, target string, msg string) error {
	d.tracker.Inc()
	fmt.Printf("[METRICS] Notification count: %d\n", d.tracker.Count())
	return d.next.Send(ctx, target, msg)
}

// ==========================================
// 3. Functional Options Pattern
// ==========================================

type Config struct {
	retryAttempts int
	logPrefix     string
	metrics       MetricsTracker
}

type Option func(*Config)

func WithRetry(attempts int) Option {
	return func(cfg *Config) {
		cfg.retryAttempts = attempts
	}
}

func WithLogger(prefix string) Option {
	return func(cfg *Config) {
		cfg.logPrefix = prefix
	}
}

func WithMetrics(tracker MetricsTracker) Option {
	return func(cfg *Config) {
		cfg.metrics = tracker
	}
}

// ==========================================
// 4. Refactored NotificationService
// ==========================================

type NotificationService struct {
	senders map[string]Sender
}

func NewNotificationService(senders map[string]Sender) *NotificationService {
	return &NotificationService{
		senders: senders,
	}
}

func (ns *NotificationService) SendNotification(ctx context.Context, targetType string, target string, msg string) error {
	if msg == "" {
		return errors.New("validation failed: message is empty")
	}
	if target == "" {
		return errors.New("validation failed: target destination is empty")
	}

	sender, ok := ns.senders[targetType]
	if !ok {
		return fmt.Errorf("unsupported notification type: %s", targetType)
	}

	return sender.Send(ctx, target, msg)
}

// Helper builder function using Functional Options to show student how to compose decorators
func BuildSender(rawSender Sender, opts ...Option) Sender {
	cfg := &Config{
		retryAttempts: 3,
		logPrefix:     "APP-LOG",
	}
	for _, opt := range opts {
		opt(cfg)
	}

	var decorated Sender = rawSender
	if cfg.metrics != nil {
		decorated = NewMetricsDecorator(cfg.metrics, decorated)
	}
	if cfg.retryAttempts > 0 {
		decorated = NewRetryDecorator(cfg.retryAttempts, decorated)
	}
	if cfg.logPrefix != "" {
		decorated = NewLoggingDecorator(cfg.logPrefix, decorated)
	}
	return decorated
}

func main() {
	ctx := context.Background()

	// Initializing raw SDKs and metrics
	emailSDK := &EmailSDK{}
	lineSDK := &LineSDK{}
	discordSDK := &DiscordSDK{}
	slackSDK := &SlackSDK{}
	metrics := &SimpleMetricsTracker{}

	// Compose configurations using Functional Options + Decorators
	emailSender := BuildSender(NewEmailAdapter(emailSDK), WithLogger("EMAIL-LOG"), WithMetrics(metrics), WithRetry(0)) // Email wants 0 retry
	lineSender := BuildSender(NewLineAdapter(lineSDK), WithLogger("LINE-LOG"), WithMetrics(metrics), WithRetry(3))
	discordSender := BuildSender(NewDiscordAdapter(discordSDK), WithLogger("DISCORD-LOG"), WithMetrics(metrics), WithRetry(3))
	slackSender := BuildSender(NewSlackAdapter(slackSDK), WithLogger("SLACK-LOG"), WithMetrics(metrics), WithRetry(3))

	senders := map[string]Sender{
		"email":   emailSender,
		"line":    lineSender,
		"discord": discordSender,
		"slack":   slackSender,
	}

	ns := NewNotificationService(senders)

	_ = ns.SendNotification(ctx, "email", "user@example.com", "Hello from Email!")
	_ = ns.SendNotification(ctx, "line", "line-user-123", "Hello from LINE!")
	_ = ns.SendNotification(ctx, "slack", "general-channel", "Hello from Slack!")
}
