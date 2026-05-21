package v1

import "errors"

var (
	ErrPromotionNotFound       = errors.New("promotion not found")
	ErrCouponCodeAlreadyExists = errors.New("coupon code already exists")
)
