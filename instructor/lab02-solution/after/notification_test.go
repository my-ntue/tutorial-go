package main

import (
	"context"
	"go-refactoring-workshop/instructor/lab02-solution/after/internal"
	"go-refactoring-workshop/instructor/lab02-solution/after/notification"
	"go-refactoring-workshop/instructor/lab02-solution/after/sdk"
	"testing"
)

func TestNotificationService_Send(t *testing.T) {
	metrics := internal.NewSimpleMetrics()

	emailSender := BuildSender(&EmailAdapter{sdk: &sdk.EmailSDK{}}, "email", WithMetrics(metrics), WithRetry(2), WithLogging(), WithAudit())
	lineSender := BuildSender(&LineAdapter{sdk: &sdk.LineClient{}}, "line", WithMetrics(metrics), WithRetry(3), WithLogging())
	discordSender := BuildSender(&DiscordAdapter{sdk: &sdk.DiscordWebhook{}}, "discord", WithMetrics(metrics), WithRetry(0), WithLogging())
	slackSender := BuildSender(&SlackAdapter{sdk: &sdk.SlackSDK{}}, "slack", WithMetrics(metrics), WithRetry(5), WithLogging(), WithAudit())

	s := notification.NewNotificationService(map[string]notification.Sender{
		"email":   emailSender,
		"line":    lineSender,
		"discord": discordSender,
		"slack":   slackSender,
	})

	ctx := context.Background()

	tests := []struct {
		name      string
		channel   string
		recipient string
		message   string
		wantErr   bool
	}{
		{
			name:      "Email delivery success",
			channel:   "email",
			recipient: "user@example.com",
			message:   "Disk Space Alert",
			wantErr:   false,
		},
		{
			name:      "LINE delivery success",
			channel:   "line",
			recipient: "U12345",
			message:   "Low balance alert",
			wantErr:   false,
		},
		{
			name:      "Discord delivery success",
			channel:   "discord",
			recipient: "http://discord.webhook/123",
			message:   "Server rebooted",
			wantErr:   false,
		},
		{
			name:      "Slack delivery success (New Requirement)",
			channel:   "slack",
			recipient: "C-SLACK-01",
			message:   "Deploy succeeded",
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := s.Send(ctx, tt.channel, tt.recipient, tt.message)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Send() error = %v, wantErr = %v", err, tt.wantErr)
			}

			if !tt.wantErr {
				sentKey := "notification.sent." + tt.channel
				if metrics.GetCount(sentKey) == 0 {
					t.Errorf("expected metric key %s to be incremented", sentKey)
				}
			}
		})
	}
}
