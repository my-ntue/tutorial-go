package main

import (
	"context"
	"fmt"

	"go-refactoring-workshop/instructor/lab02-solution/after/internal"
	"go-refactoring-workshop/instructor/lab02-solution/after/notification"
	"go-refactoring-workshop/instructor/lab02-solution/after/sdk"
)

// Adapters translating legacy SDK interface into standard notification.Sender

type EmailAdapter struct {
	sdk *sdk.EmailSDK
}

func (a *EmailAdapter) Send(ctx context.Context, recipient string, msg string) error {
	_, err := a.sdk.SendMail(recipient, "System Alert", msg)
	return err
}

type LineAdapter struct {
	sdk *sdk.LineClient
}

func (a *LineAdapter) Send(ctx context.Context, recipient string, msg string) error {
	return a.sdk.Push(recipient, []string{msg})
}

type DiscordAdapter struct {
	sdk *sdk.DiscordWebhook
}

func (a *DiscordAdapter) Send(ctx context.Context, recipient string, msg string) error {
	payload := sdk.DiscordPayload{
		Content:  msg,
		Username: "SystemNotifier",
	}
	_, err := a.sdk.Execute(recipient, payload)
	return err
}

type SlackAdapter struct {
	sdk *sdk.SlackSDK
}

func (a *SlackAdapter) Send(ctx context.Context, recipient string, msg string) error {
	_, err := a.sdk.PostMessage(recipient, msg, map[string]string{"type": "system"})
	return err
}

// Configurator helper leveraging Functional Options
type SenderBuilder struct {
	sender  notification.Sender
	channel string
	metrics notification.MetricsCollector
}

type Option func(*SenderBuilder)

func WithLogging() Option {
	return func(b *SenderBuilder) {
		b.sender = notification.NewLoggingDecorator(b.sender)
	}
}

func WithMetrics(metrics notification.MetricsCollector) Option {
	return func(b *SenderBuilder) {
		b.sender = notification.NewMetricsDecorator(b.sender, b.channel, metrics)
	}
}

func WithRetry(attempts int) Option {
	return func(b *SenderBuilder) {
		if attempts > 1 {
			b.sender = notification.NewRetryDecorator(b.sender, attempts)
		}
	}
}

func WithAudit() Option {
	return func(b *SenderBuilder) {
		b.sender = notification.NewAuditDecorator(b.sender, b.channel)
	}
}

func BuildSender(base notification.Sender, channel string, opts ...Option) notification.Sender {
	builder := &SenderBuilder{sender: base, channel: channel}
	for _, opt := range opts {
		opt(builder)
	}
	return builder.sender
}

func main() {
	ctx := context.Background()
	metrics := internal.NewSimpleMetrics()

	// 1. Initialize Adapters
	emailSender := BuildSender(&EmailAdapter{sdk: &sdk.EmailSDK{}}, "email", WithMetrics(metrics), WithRetry(2), WithLogging(), WithAudit())
	lineSender := BuildSender(&LineAdapter{sdk: &sdk.LineClient{}}, "line", WithMetrics(metrics), WithRetry(3), WithLogging())
	discordSender := BuildSender(&DiscordAdapter{sdk: &sdk.DiscordWebhook{}}, "discord", WithMetrics(metrics), WithRetry(0), WithLogging())
	slackSender := BuildSender(&SlackAdapter{sdk: &sdk.SlackSDK{}}, "slack", WithMetrics(metrics), WithRetry(5), WithLogging(), WithAudit())

	// 2. Initialize Service
	ns := notification.NewNotificationService(map[string]notification.Sender{
		"email":   emailSender,
		"line":    lineSender,
		"discord": discordSender,
		"slack":   slackSender,
	})

	fmt.Println("--- [SOLUTION] Sending System Notifications ---")
	_ = ns.Send(ctx, "email", "admin@company.com", "System disk space is low (92%)")
	_ = ns.Send(ctx, "slack", "general-channel", "Database connection pool exhausted")
}
