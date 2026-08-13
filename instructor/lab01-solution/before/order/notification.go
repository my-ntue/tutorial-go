package order

import "context"

type IOrderNotification interface {
	SendConfirmation(ctx context.Context, o *Order) error
}
