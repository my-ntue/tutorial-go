package sdk

import (
	"errors"
	"fmt"
)

// EmailSDK simulates a legacy third-party Email service.
type EmailSDK struct{}

func (s *EmailSDK) SendMail(to string, subject string, body string) (string, error) {
	if to == "" || subject == "" || body == "" {
		return "", errors.New("email sdk: invalid parameters")
	}
	fmt.Printf("[EmailSDK] Mail sent to %s: %s\n", to, subject)
	return "email-msg-id-12345", nil
}

// LineClient simulates a LINE messaging service SDK.
type LineClient struct{}

func (c *LineClient) Push(userID string, messages []string) error {
	if userID == "" || len(messages) == 0 {
		return errors.New("line client: missing user ID or message content")
	}
	fmt.Printf("[LineClient] Push messages to %s: %v\n", userID, messages)
	return nil
}

// DiscordPayload represents payload structure expected by DiscordWebhook SDK.
type DiscordPayload struct {
	Content  string
	Username string
}

// DiscordWebhook simulates a Discord Webhook API.
type DiscordWebhook struct{}

func (d *DiscordWebhook) Execute(webhookURL string, payload DiscordPayload) (int, error) {
	if webhookURL == "" || payload.Content == "" {
		return 400, errors.New("discord webhook: bad request")
	}
	fmt.Printf("[DiscordWebhook] Sent content: %s\n", payload.Content)
	return 204, nil
}

// SlackSDK Simulation (New Requirement)
type SlackSDK struct{}

type SlackResponse struct {
	OK      bool
	Error   string
	Message string
}

func (s *SlackSDK) PostMessage(channelID string, text string, metadata map[string]string) (*SlackResponse, error) {
	if channelID == "" || text == "" {
		return &SlackResponse{OK: false, Error: "missing channel or text"}, errors.New("slack: bad request")
	}
	fmt.Printf("[SlackSDK] Posted message to %s (meta: %v): %s\n", channelID, metadata, text)
	return &SlackResponse{OK: true, Message: "posted successfully"}, nil
}
