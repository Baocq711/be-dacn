package v1

import "time"

type ClientTimeoutConfig struct {
	GetActivePromotions    time.Duration
	ValidatePromotion      time.Duration
	ListPromotions         time.Duration
	CreatePromotion        time.Duration
	GetPromotionById       time.Duration
	UpdatePromotion        time.Duration
	DeletePromotion        time.Duration
	GetPromotionUsageStats time.Duration
}

type ClientTimeWaitConfig struct {
	GetActivePromotions    time.Duration
	ValidatePromotion      time.Duration
	ListPromotions         time.Duration
	CreatePromotion        time.Duration
	GetPromotionById       time.Duration
	UpdatePromotion        time.Duration
	DeletePromotion        time.Duration
	GetPromotionUsageStats time.Duration
}
