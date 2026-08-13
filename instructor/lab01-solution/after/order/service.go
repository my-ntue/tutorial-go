package order

import (
	"context"
	"fmt"
)

// OrderService complies with SOLID and Idiomatic Go.
type OrderService struct {
	writer           OrderWriter
	notifier         Notifier
	logger           AuditLogger
	discountPolicies map[string]DiscountPolicy
}

func NewOrderService(
	writer OrderWriter,
	notifier Notifier,
	logger AuditLogger,
	policies map[string]DiscountPolicy,
) *OrderService {
	return &OrderService{
		writer:           writer,
		notifier:         notifier,
		logger:           logger,
		discountPolicies: policies,
	}
}

func (s *OrderService) CreateOrder(
	ctx context.Context,
	orderID string,
	customerID string,
	customerType string,
	items []OrderItem,
) (*Order, error) {

	// 1. Validation using early returns to remove deep nesting
	if customerID == "" {
		return nil, ErrInvalidCustomerID
	}
	if len(items) == 0 {
		return nil, ErrItemsCannotBeEmpty
	}
	for _, item := range items {
		if item.Price <= 0 {
			return nil, ErrInvalidItemPrice
		}
		if item.Quantity <= 0 {
			return nil, ErrInvalidQuantity
		}
	}

	// 2. Subtotal Calculation
	subtotal := 0
	for _, item := range items {
		subtotal += item.Price * item.Quantity
	}

	// 3. Discount calculation using OCP-compliant strategy map
	policy, ok := s.discountPolicies[customerType]
	if !ok {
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
		ID:           orderID,
		CustomerID:   customerID,
		CustomerType: customerType,
		Items:        items,
		Subtotal:     subtotal,
		Discount:     discount,
		ShippingFee:  shippingFee,
		Total:        total,
		Status:       "pending",
	}

	// 5. Database Persistence with proper error wrapping (%w)
	err := s.writer.Save(ctx, order)
	if err != nil {
		s.logger.Log(ctx, fmt.Sprintf("Failed to create order %s: %v", orderID, err))
		return nil, fmt.Errorf("database error: %w", err)
	}

	// 6. Notification
	err = s.notifier.SendConfirmation(ctx, orderID, total)
	if err != nil {
		s.logger.Log(ctx, fmt.Sprintf("Notification failed for order %s: %v", orderID, err))
	}

	// 7. Audit Logging
	s.logger.Log(ctx, fmt.Sprintf("Order %s successfully created with total %d", orderID, total))

	return order, nil
}
