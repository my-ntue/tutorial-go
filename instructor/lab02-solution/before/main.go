package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Concrete third-party SDKs with completely incompatible APIs (representing Adapters requirement)
type EmailSDK struct{}

func (s *EmailSDK) SendRawEmail(to string, body string) error {
	if to == "" || body == "" {
		return errors.New("email sdk: invalid params")
	}
	fmt.Printf("[EmailSDK] Sending raw email to %s: %s\n", to, body)
	return nil
}

type LineSDK struct{}

func (s *LineSDK) PushMessage(userId string, content []string) error {
	if userId == "" || len(content) == 0 {
		return errors.New("line sdk: invalid params")
	}
	fmt.Printf("[LineSDK] Push message to %s: %s\n", userId, strings.Join(content, " "))
	return nil
}

type DiscordSDK struct{}

func (s *DiscordSDK) SendWebhook(webhookURL string, payload map[string]interface{}) error {
	if webhookURL == "" || payload == nil {
		return errors.New("discord sdk: invalid params")
	}
	fmt.Printf("[DiscordSDK] Send Webhook to %s, message: %s\n", webhookURL, payload["content"])
	return nil
}

// NotificationService has everything hardcoded inside one single function.
// All logic (Validation, Switch, Logging, Retry, Metrics) is tightly coupled.
type NotificationService struct {
	emailSDK   *EmailSDK
	lineSDK    *LineSDK
	discordSDK *DiscordSDK

	// Configs (forced to be initialized and passed in constructor or modified directly)
	retryAttempts int
	logPrefix     string
	metricsCount  int
}

func NewNotificationService() *NotificationService {
	return &NotificationService{
		emailSDK:      &EmailSDK{},
		lineSDK:       &LineSDK{},
		discordSDK:    &DiscordSDK{},
		retryAttempts: 3,
		logPrefix:     "APP-LOG",
	}
}

// SendNotification does everything. It takes target parameters for all SDKs in a messy way or relies on format conventions.
// To support retry, logging, metrics, everything is coupled in switch.
func (ns *NotificationService) SendNotification(ctx context.Context, targetType string, target string, msg string) error {
	// 1. Validation
	if msg == "" {
		return errors.New("validation failed: message is empty")
	}
	if target == "" {
		return errors.New("validation failed: target destination is empty")
	}

	// 2. Metrics (simulation)
	ns.metricsCount++
	fmt.Printf("[METRICS] Notification count: %d\n", ns.metricsCount)

	// 3. Logging
	fmt.Printf("[%s] [%s] Starting sending notification to %s\n", ns.logPrefix, time.Now().Format(time.RFC3339), target)

	var err error
	switch targetType {
	case "email":
		// Email does not want retry
		err = ns.emailSDK.SendRawEmail(target, msg)
	case "line":
		// LINE wants retry
		for i := 0; i < ns.retryAttempts; i++ {
			err = ns.lineSDK.PushMessage(target, []string{msg})
			if err == nil {
				break
			}
			fmt.Printf("[RETRY] LINE failed, retrying %d...\n", i+1)
		}
	case "discord":
		// Discord wants retry
		for i := 0; i < ns.retryAttempts; i++ {
			payload := map[string]interface{}{"content": msg}
			err = ns.discordSDK.SendWebhook(target, payload)
			if err == nil {
				break
			}
			fmt.Printf("[RETRY] Discord failed, retrying %d...\n", i+1)
		}
	default:
		err = fmt.Errorf("unsupported notification type: %s", targetType)
	}

	// 4. Final Logging
	if err != nil {
		fmt.Printf("[%s] Error sending notification: %v\n", ns.logPrefix, err)
		return err
	}
	fmt.Printf("[%s] Notification sent successfully\n", ns.logPrefix)
	return nil
}

func main() {
	ns := NewNotificationService()
	ctx := context.Background()

	_ = ns.SendNotification(ctx, "email", "user@example.com", "Hello from Email!")
	_ = ns.SendNotification(ctx, "line", "line-user-123", "Hello from LINE!")
}
