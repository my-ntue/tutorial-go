package notification

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go-refactoring-workshop/instructor/lab02-solution/before/internal"
	"go-refactoring-workshop/instructor/lab02-solution/before/sdk"
)

// NotificationService is the legacy service containing hardcoded logic for sending notifications.
type NotificationService struct {
	emailSDK   *sdk.EmailSDK
	lineSDK    *sdk.LineClient
	discordSDK *sdk.DiscordWebhook
	metrics    *internal.SimpleMetrics
}

func NewNotificationService(metrics *internal.SimpleMetrics) *NotificationService {
	return &NotificationService{
		emailSDK:   &sdk.EmailSDK{},
		lineSDK:    &sdk.LineClient{},
		discordSDK: &sdk.DiscordWebhook{},
		metrics:    metrics,
	}
}

func (s *NotificationService) Send(
	ctx context.Context,
	channel string,
	recipient string,
	message string,
) error {
	// Base validation
	if message == "" {
		return errors.New("message cannot be empty")
	}
	if recipient == "" {
		return errors.New("recipient cannot be empty")
	}

	started := time.Now()

	switch channel {
	case "email":
		s.metrics.Increment("notification.sent.email")
		fmt.Printf("[INFO] [EMAIL] Starting email transmission to %s\n", recipient)

		// Email retry logic (Email retry limit is 3 in legacy code, but new requirement will change this)
		var err error
		for attempt := 0; attempt < 3; attempt++ {
			_, err = s.emailSDK.SendMail(recipient, "System Alert", message)
			if err == nil {
				break
			}
			fmt.Printf("[WARN] [EMAIL] Attempt %d failed: %v\n", attempt+1, err)
		}

		duration := time.Since(started)
		fmt.Printf("[INFO] [EMAIL] Finished transmission in %v\n", duration)

		if err != nil {
			s.metrics.Increment("notification.failed.email")
			return fmt.Errorf("email delivery failed after retries: %v", err)
		}

		// Audit Logging for Email
		fmt.Printf("[AUDIT] Notification sent via email to %s\n", recipient)

	case "line":
		s.metrics.Increment("notification.sent.line")
		fmt.Printf("[INFO] [LINE] Starting LINE push message to %s\n", recipient)

		// LINE retry logic
		var err error
		for attempt := 0; attempt < 3; attempt++ {
			err = s.lineSDK.Push(recipient, []string{message})
			if err == nil {
				break
			}
			fmt.Printf("[WARN] [LINE] Attempt %d failed: %v\n", attempt+1, err)
		}

		duration := time.Since(started)
		fmt.Printf("[INFO] [LINE] Finished transmission in %v\n", duration)

		if err != nil {
			s.metrics.Increment("notification.failed.line")
			return fmt.Errorf("line delivery failed after retries: %v", err)
		}

	case "discord":
		s.metrics.Increment("notification.sent.discord")
		fmt.Printf("[INFO] [DISCORD] Starting Discord webhook execute to %s\n", recipient)

		// Discord does not retry, but legacy code had it hardcoded with 1 attempt
		var err error
		payload := sdk.DiscordPayload{
			Content:  message,
			Username: "SystemNotifier",
		}
		_, err = s.discordSDK.Execute(recipient, payload)

		duration := time.Since(started)
		fmt.Printf("[INFO] [DISCORD] Finished transmission in %v\n", duration)

		if err != nil {
			s.metrics.Increment("notification.failed.discord")
			return fmt.Errorf("discord delivery failed: %v", err)
		}

	default:
		return fmt.Errorf("unsupported channel: %s", channel)
	}

	return nil
}
