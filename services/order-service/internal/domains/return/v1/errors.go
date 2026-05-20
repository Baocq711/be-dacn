package v1

import "errors"

var (
	ErrReturnRequestNotFound        = errors.New("return request not found")
	ErrReturnRequestForbidden       = errors.New("return request forbidden")
	ErrReturnRequestInvalidStatus   = errors.New("return request invalid status")
	ErrReturnRequestAlreadyExists   = errors.New("return request already exists for this order")
	ErrReturnRequestOrderNotEligible = errors.New("order is not eligible for return")
	ErrReturnQuantityExceeded       = errors.New("return quantity exceeds purchased quantity")
)
