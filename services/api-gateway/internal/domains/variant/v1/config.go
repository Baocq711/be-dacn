package v1

import "time"

type ClientTimeoutConfig struct {
	ListVariantsByProductId time.Duration
	CreateVariant           time.Duration
	GetVariantById          time.Duration
	GetVariantBySku         time.Duration
	UpdateVariant           time.Duration
	DeleteVariant           time.Duration
}

type ClientTimeWaitConfig struct {
	ListVariantsByProductId time.Duration
	CreateVariant           time.Duration
	GetVariantById          time.Duration
	GetVariantBySku         time.Duration
	UpdateVariant           time.Duration
	DeleteVariant           time.Duration
}
