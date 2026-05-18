package v1

import "errors"

var (
	ErrOrderNotFound             = errors.New("order not found")
	ErrOrderCannotCancel         = errors.New("order cannot cancel")
	ErrOrderEmptyItems           = errors.New("order empty items")
	ErrInvalidStatusTransition   = errors.New("invalid order status transition")
)
