package v1

import "errors"

var (
	ErrPromotionNotFound       = errors.New("promotion not found")
	ErrCouponCodeAlreadyExists = errors.New("coupon code already exists")
	ErrPromotionExpired        = errors.New("promotion expired")
	ErrPromotionInactive       = errors.New("promotion inactive")
	ErrUsageLimitReached       = errors.New("usage limit reached")
	ErrMinOrderNotMet          = errors.New("min order amount not met")
	ErrProductNotApplicable    = errors.New("product not applicable")
)
