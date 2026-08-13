package payment

import "context"

type PaymentMethod interface {
	Pay(ctx context.Context, amount int, orderID string) (string, error)
}

type PaymentRecord struct {
	ID         string
	CustomerID string
	Amount     int
	Method     string
	Status     string
	ProviderID string
}

type PaymentStore interface {
	Save(ctx context.Context, p *PaymentRecord) error
}

type AuditLogger interface {
	Log(ctx context.Context, msg string)
}

type MetricsTracker interface {
	Increment(key string)
}
