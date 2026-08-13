package main

import (
	"context"
	"fmt"
	"go-refactoring-workshop/instructor/lab02-solution/before/internal"
	"go-refactoring-workshop/instructor/lab02-solution/before/notification"
)

func main() {
	ctx := context.Background()
	metrics := internal.NewSimpleMetrics()
	ns := notification.NewNotificationService(metrics)

	fmt.Println("--- Sending System Notifications ---")
	err := ns.Send(ctx, "email", "admin@company.com", "System disk space is low (92%)")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	err = ns.Send(ctx, "line", "LINE-USER-ID-X", "Your verification code is 482910")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}
