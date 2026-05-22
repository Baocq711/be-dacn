package v1

import "errors"

var (
	ErrEarnPointsFailed   = errors.New("earn points failed")
	ErrRefundPointsFailed = errors.New("refund points failed")
)
