package v1

import "errors"

var (
	ErrFlashSaleNotFound = errors.New("flash sale not found")
	ErrStockLimitReached = errors.New("flash sale item stock limit reached")
)
