package v1

import "errors"

var (
	ErrValidatePromotionFailed    = errors.New("validate promotion failed")
	ErrRecordPromotionUsageFailed = errors.New("record promotion usage failed")
	ErrInvalidPromotionResponse   = errors.New("invalid promotion response")
	ErrPromotionLimitExceeded     = errors.New("promotion limit exceeded")
)
