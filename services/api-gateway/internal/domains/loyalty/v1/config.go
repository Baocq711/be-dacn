package v1

import "time"

type ClientTimeoutConfig struct {
	GetPointsBalance time.Duration
	GetPointHistory  time.Duration
	RedeemPoints     time.Duration
	AdjustPoints     time.Duration
}

type ClientTimeWaitConfig struct {
	GetPointsBalance time.Duration
	GetPointHistory  time.Duration
	RedeemPoints     time.Duration
	AdjustPoints     time.Duration
}
