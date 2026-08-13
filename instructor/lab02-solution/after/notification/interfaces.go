package notification

import "context"

// Sender interface representing core delivery abstraction (DIP / Adapter)
type Sender interface {
	Send(ctx context.Context, recipient string, msg string) error
}

// SenderFunc is a Go-specific function type representing the Strategy/Adapter approach
type SenderFunc func(ctx context.Context, recipient string, msg string) error

func (f SenderFunc) Send(ctx context.Context, recipient string, msg string) error {
	return f(ctx, recipient, msg)
}
