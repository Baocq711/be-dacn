package v1

import "errors"

var (
	ErrInsufficientPoints       = errors.New("insufficient loyalty points")
	ErrUserNotFound             = errors.New("user not found")
	ErrPointTransactionNotFound = errors.New("point transaction not found")
)
