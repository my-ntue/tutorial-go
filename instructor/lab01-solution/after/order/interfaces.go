package order

import "context"

// OrderWriter represents a small interface needed by the OrderService (ISP + Consumer-defined Interface)
type OrderWriter interface {
	Save(ctx context.Context, o *Order) error
}

// Notifier represents notification abstraction
type Notifier interface {
	SendConfirmation(ctx context.Context, orderID string, total int) error
}

// AuditLogger represents logging abstraction
type AuditLogger interface {
	Log(ctx context.Context, msg string)
}

// DiscountPolicy represents calculation logic abstraction (Strategy Pattern / Go function alternative)
type DiscountPolicy interface {
	CalculateDiscount(subtotal int) int
}

// DiscountPolicyFunc allows ordinary functions to satisfy the DiscountPolicy interface
type DiscountPolicyFunc func(subtotal int) int

func (f DiscountPolicyFunc) CalculateDiscount(subtotal int) int {
	return f(subtotal)
}
