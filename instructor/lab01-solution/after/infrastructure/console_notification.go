package infrastructure

import (
	"context"
	"fmt"
)

type ConsoleNotification struct{}

func NewConsoleNotification() *ConsoleNotification {
	return &ConsoleNotification{}
}

func (n *ConsoleNotification) SendConfirmation(ctx context.Context, orderID string, total int) error {
	fmt.Printf("[NOTIFICATION] Order %s created. Total Price: %d\n", orderID, total)
	return nil
}
