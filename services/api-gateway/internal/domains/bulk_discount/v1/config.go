package v1

import "time"

type ClientTimeoutConfig struct {
	GetBulkDiscountTiersForProduct time.Duration
	ListBulkDiscountTiers          time.Duration
	CreateBulkDiscountTier         time.Duration
	GetBulkDiscountTierById        time.Duration
	UpdateBulkDiscountTier         time.Duration
	DeleteBulkDiscountTier         time.Duration
}

type ClientTimeWaitConfig struct {
	GetBulkDiscountTiersForProduct time.Duration
	ListBulkDiscountTiers          time.Duration
	CreateBulkDiscountTier         time.Duration
	GetBulkDiscountTierById        time.Duration
	UpdateBulkDiscountTier         time.Duration
	DeleteBulkDiscountTier         time.Duration
}
