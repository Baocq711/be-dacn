package v1

import "time"

type ClientTimeoutConfig struct {
	GetPointsBalance time.Duration
	GetPointHistory  time.Duration
	EarnPoints       time.Duration
	RedeemPoints     time.Duration
	RefundPoints     time.Duration
	AdjustPoints     time.Duration
}

type ClientTimeWaitConfig struct {
	GetPointsBalance time.Duration
	GetPointHistory  time.Duration
	EarnPoints       time.Duration
	RedeemPoints     time.Duration
	RefundPoints     time.Duration
	AdjustPoints     time.Duration
}
