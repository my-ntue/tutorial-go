package main

import (
	"context"
	"go-refactoring-workshop/instructor/lab02-solution/before/internal"
	"go-refactoring-workshop/instructor/lab02-solution/before/notification"
	"testing"
)

func TestNotificationService_Send(t *testing.T) {
	metrics := internal.NewSimpleMetrics()
	s := notification.NewNotificationService(metrics)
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
			name:      "Empty message error",
			channel:   "email",
			recipient: "user@example.com",
			message:   "",
			wantErr:   true,
		},
		{
			name:      "Empty recipient error",
			channel:   "email",
			recipient: "",
			message:   "Disk Space Alert",
			wantErr:   true,
		},
		{
			name:      "Unsupported channel error",
			channel:   "wechat",
			recipient: "wechat123",
			message:   "Disk Space Alert",
			wantErr:   true,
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
