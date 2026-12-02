package walleterror

import (
	"errors"
)

var (
	ErrInvalidAmount = errors.New("amount must be greater than zero")
	ErrInsufficientFunds = errors.New("insufficient wallet balance")
)