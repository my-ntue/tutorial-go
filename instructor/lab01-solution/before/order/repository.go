package order

import (
	"context"
)

// IOrderRepository is a bloated Java-style interface.
// OrderService only uses Create and FindByID, but any implementation must implement all methods.
type IOrderRepository interface {
	Create(ctx context.Context, o *Order) error
	Update(ctx context.Context, o *Order) error
	Delete(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*Order, error)
	FindByCustomerID(ctx context.Context, customerID string) ([]*Order, error)
	List(ctx context.Context, limit, offset int) ([]*Order, error)
	Count(ctx context.Context) (int, error)
	Export(ctx context.Context, format string) ([]byte, error)
}
