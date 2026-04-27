package v1

import "errors"

var (
	ErrVariantNotFound     = errors.New("variant not found")
	ErrInsufficientStock   = errors.New("insufficient stock")
	ErrReserveStockFailed  = errors.New("reserve stock failed")
	ErrReleaseStockFailed  = errors.New("release stock failed")
	ErrDeductStockFailed   = errors.New("deduct stock failed")
	ErrReturnStockFailed   = errors.New("return stock failed")
	ErrStockMovementFailed = errors.New("stock movement failed")
)
