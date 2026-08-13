package notification

import (
	"context"
	"errors"
	"fmt"
)

// NotificationService coordinates composed Sender objects.
type NotificationService struct {
	senders map[string]Sender
}

func NewNotificationService(senders map[string]Sender) *NotificationService {
	return &NotificationService{
		senders: senders,
	}
}

func (s *NotificationService) Send(
	ctx context.Context,
	channel string,
	recipient string,
	message string,
) error {
	if message == "" {
		return errors.New("message cannot be empty")
	}
	if recipient == "" {
		return errors.New("recipient cannot be empty")
	}

	sender, ok := s.senders[channel]
	if !ok {
		return fmt.Errorf("unsupported channel: %s", channel)
	}

	return sender.Send(ctx, recipient, message)
}
