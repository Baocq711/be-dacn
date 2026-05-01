package v1

import "errors"

var (
	ErrPaymentNotFound       = errors.New("payment not found")
	ErrInvalidPaymentState   = errors.New("invalid payment state")
	ErrPaymentMethodNotVnpay = errors.New("payment method is not VNPAY")
	ErrInvalidSignature      = errors.New("invalid Vnpay signature")
	ErrAmountMismatch        = errors.New("payment amount mismatch")
	ErrPaymentExpired        = errors.New("payment Url has expired")
)
