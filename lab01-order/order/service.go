package order

import (
	"context"
	"fmt"
)

// OrderServiceImpl is a God Service.
// It directly depends on concrete infrastructure implementations (DIP violation).
// It contains validation, calculation, persistence, notification, logging, and error handling.
type OrderServiceImpl struct {
	repo             OrderCreator
	notifier         OrderNotifier
	logger           AuditLogger
	discountPolicies map[string]DiscountPolicy
}

type OrderCreator interface {
	Create(ctx context.Context, id string, order interface{}) error
}

type OrderNotifier interface {
	SendConfirmation(ctx context.Context, orderID string, total int) error
}

type AuditLogger interface {
	Log(ctx context.Context, msg string)
}

func NewOrderServiceImpl(
	repo 		OrderCreator,
	notifier 	OrderNotifier,
	logger 		AuditLogger,
	policies 	map[string]DiscountPolicy,
) *OrderServiceImpl {
	// Violation of DIP: service constructs its own concrete infrastructure dependencies.
	return &OrderServiceImpl{
		repo:     			repo,
		notifier: 			notifier,
		logger:   			logger,
		discountPolicies: 	policies,
	}
}

type DiscountPolicy interface {
	CalculateDiscount(subtotal int) int
}

type DiscountPolicyFunc func(subtotal int) int

func (f DiscountPolicyFunc) CalculateDiscount(subtotal int) int {
	return f(subtotal)
}

// Custom getter to allow test verification of internal memory repo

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

	policy, ok := s.discountPolicies[customerType]
	if !ok{
		return nil, ErrUnsupportedCustomer
	}
	discount := policy.CalculateDiscount(subtotal)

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
