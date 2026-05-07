package v1

import "errors"

var (
	ErrCheckStockFailed    = errors.New("check stock failed")
	ErrReserveStockFailed  = errors.New("reserve stock failed")
	ErrReleaseStockFailed  = errors.New("release stock failed")
	ErrDeductStockFailed   = errors.New("deduct stock failed")
	ErrReturnStockFailed   = errors.New("return stock failed")
	ErrInvalidStockRequest = errors.New("invalid stock request")
)
