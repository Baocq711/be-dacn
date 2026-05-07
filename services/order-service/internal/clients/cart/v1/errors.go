package v1

import "errors"

var (
	ErrGetCartForCheckoutFailed     = errors.New("get cart for checkout failed")
	ErrClearCartAfterCheckoutFailed = errors.New("clear cart after checkout failed")
	ErrInvalidCartResponse          = errors.New("invalid cart response")
)
