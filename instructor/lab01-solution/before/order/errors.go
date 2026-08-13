package order

import "errors"

// Sentinel errors representing poor design of errors (no structured custom type, or just basic strings)
var (
	ErrInvalidCustomerID   = errors.New("invalid customer id")
	ErrItemsCannotBeEmpty  = errors.New("items cannot be empty")
	ErrInvalidItemPrice    = errors.New("invalid item price")
	ErrInvalidQuantity     = errors.New("invalid quantity")
	ErrUnsupportedCustomer = errors.New("unsupported customer type")
	ErrOrderTooSmall       = errors.New("order total must be at least 1")
)
