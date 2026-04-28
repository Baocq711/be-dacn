package v1

import "time"

type ClientTimeoutConfig struct {
	CheckStock           time.Duration
	GetStockInfo         time.Duration
	UpdateStock          time.Duration
	SetLowStockThreshold time.Duration
	SetAllowPreOrder     time.Duration
	ListLowStockVariants time.Duration
	GetStockMovements    time.Duration
	ReserveStock         time.Duration
	ReleaseStock         time.Duration
	DeductStock          time.Duration
	ReturnStock          time.Duration
}

type ClientTimeWaitConfig struct {
	CheckStock           time.Duration
	GetStockInfo         time.Duration
	UpdateStock          time.Duration
	SetLowStockThreshold time.Duration
	SetAllowPreOrder     time.Duration
	ListLowStockVariants time.Duration
	GetStockMovements    time.Duration
	ReserveStock         time.Duration
	ReleaseStock         time.Duration
	DeductStock          time.Duration
	ReturnStock          time.Duration
}
