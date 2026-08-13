package order

import (
	"context"
	"fmt"
	"go-refactoring-workshop/instructor/lab01-solution/before/infrastructure"
)

// OrderServiceImpl is a God Service.
// It directly depends on concrete infrastructure implementations (DIP violation).
// It contains validation, calculation, persistence, notification, logging, and error handling.
type OrderServiceImpl struct {
	repo     *infrastructure.MemoryOrderRepository
	notifier *infrastructure.ConsoleNotification
	logger   *infrastructure.AuditLogger
}

func NewOrderServiceImpl() *OrderServiceImpl {
	// Violation of DIP: service constructs its own concrete infrastructure dependencies.
	return &OrderServiceImpl{
		repo:     infrastructure.NewMemoryOrderRepository(),
		notifier: infrastructure.NewConsoleNotification(),
		logger:   infrastructure.NewAuditLogger(),
	}
}

// Custom getter to allow test verification of internal memory repo
func (s *OrderServiceImpl) GetRepo() *infrastructure.MemoryOrderRepository {
	return s.repo
}

func (s *OrderServiceImpl) CreateOrder(
	ctx context.Context,
	orderID string,
	customerID string,
	customerType string,
	items []OrderItem,
) (*Order, error) {

	// 1. Validation with deep nesting
	if customerID == "" {
		return nil, ErrInvalidCustomerID
	} else {
		if len(items) == 0 {
			return nil, ErrItemsCannotBeEmpty
		} else {
			for _, item := range items {
				if item.Price <= 0 {
					return nil, ErrInvalidItemPrice
				}
				if item.Quantity <= 0 {
					return nil, ErrInvalidQuantity
				}
			}
		}
	}

	// 2. Subtotal Calculation
	subtotal := 0
	for _, item := range items {
		subtotal += item.Price * item.Quantity
	}

	// 3. Discount calculation (OCP Violation - switch statement)
	discount := 0
	switch customerType {
	case "normal":
		discount = 0
	case "vip":
		discount = subtotal / 10 // 10% discount
	case "student":
		discount = subtotal * 5 / 100 // 5% discount
	default:
		return nil, ErrUnsupportedCustomer
	}

	// 4. Shipping Calculation
	shippingFee := 100
	if subtotal >= 2000 {
		shippingFee = 0
	}

	total := subtotal - discount + shippingFee

	if total < 1 {
		return nil, ErrOrderTooSmall
	}

	order := &Order{
		id:           orderID,
		customerID:   customerID,
		customerType: customerType,
		items:        items,
		subtotal:     subtotal,
		discount:     discount,
		shippingFee:  shippingFee,
		total:        total,
		status:       "pending",
	}

	// 5. Database Persistence with poor error wrapping (No %w wrapping)
	err := s.repo.Create(ctx, orderID, order)
	if err != nil {
		s.logger.Log(ctx, fmt.Sprintf("Failed to create order %s: %s", orderID, err.Error()))
		return nil, fmt.Errorf("repository error: %v", err)
	}

	// 6. Notification
	err = s.notifier.SendConfirmation(ctx, orderID, total)
	if err != nil {
		s.logger.Log(ctx, fmt.Sprintf("Notification failed for order %s: %s", orderID, err.Error()))
	}

	// 7. Audit Logging
	s.logger.Log(ctx, fmt.Sprintf("Order %s successfully created with total %d", orderID, total))

	return order, nil
}
