package order_error

import(
	"errors"
)

var(
	ErrEmptyItems = errors.New("order has no items")
	ErrNegativePrice = errors.New("item price cannot be negative")
)