package main

import (
	"context"
	"testing"
)

func TestNotificationService_SendNotification(t *testing.T) {
	ns := NewNotificationService()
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
