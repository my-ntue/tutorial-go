package infrastructure

import (
	"context"
	"fmt"
	"time"
)

type AuditLogger struct{}

func NewAuditLogger() *AuditLogger {
	return &AuditLogger{}
}

func (l *AuditLogger) Log(ctx context.Context, msg string) {
	fmt.Printf("[AUDIT LOG] [%s] %s\n", time.Now().Format(time.RFC3339), msg)
}
