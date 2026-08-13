package main

import (
	"context"
	"testing"
)

func TestNotificationService_SendNotification(t *testing.T) {
	metrics := &SimpleMetricsTracker{}

	emailSender := BuildSender(NewEmailAdapter(&EmailSDK{}), WithLogger("EMAIL-LOG"), WithMetrics(metrics), WithRetry(0))
	lineSender := BuildSender(NewLineAdapter(&LineSDK{}), WithLogger("LINE-LOG"), WithMetrics(metrics), WithRetry(3))
	discordSender := BuildSender(NewDiscordAdapter(&DiscordSDK{}), WithLogger("DISCORD-LOG"), WithMetrics(metrics), WithRetry(3))
	slackSender := BuildSender(NewSlackAdapter(&SlackSDK{}), WithLogger("SLACK-LOG"), WithMetrics(metrics), WithRetry(3))

	senders := map[string]Sender{
		"email":   emailSender,
		"line":    lineSender,
		"discord": discordSender,
		"slack":   slackSender,
	}

	ns := NewNotificationService(senders)
	ctx := context.Background()

	tests := []struct {
		name       string
		targetType string
		target     string
		msg        string
		wantErr    bool
	}{
		{
			name:       "Send Email successfully",
			targetType: "email",
			target:     "test@example.com",
			msg:        "Hello Email",
			wantErr:    false,
		},
		{
			name:       "Send LINE successfully",
			targetType: "line",
			target:     "line-id-abc",
			msg:        "Hello LINE",
			wantErr:    false,
		},
		{
			name:       "Send Discord successfully",
			targetType: "discord",
			target:     "http://discord.webhook/url",
			msg:        "Hello Discord",
			wantErr:    false,
		},
		{
			name:       "Send Slack successfully (New Requirement)",
			targetType: "slack",
			target:     "random-channel",
			msg:        "Hello Slack",
			wantErr:    false,
		},
		{
			name:       "Invalid message - fail",
			targetType: "email",
			target:     "test@example.com",
			msg:        "",
			wantErr:    true,
		},
		{
			name:       "Invalid target - fail",
			targetType: "email",
			target:     "",
			msg:        "Hello",
			wantErr:    true,
		},
		{
			name:       "Unsupported type - fail",
			targetType: "telegrams",
			target:     "user123",
			msg:        "Hello",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ns.SendNotification(ctx, tt.targetType, tt.target, tt.msg)
			if (err != nil) != tt.wantErr {
				t.Errorf("SendNotification() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
