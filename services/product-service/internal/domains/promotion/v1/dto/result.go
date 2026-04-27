package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	"github.com/google/uuid"
)

type CreatePromotionResult struct {
	PromotionId       uuid.UUID
	Name              string
	Description       *string
	DiscountType      enum.DiscountType
	DiscountValue     int64
	TargetType        enum.PromotionTargetType
	CouponCode        *string
	MinOrderAmount    int64
	MaxDiscountAmount *int64
	UsageLimit        *int64
	PerUserLimit      *int64
	UsageCount        int64
	StartDate         time.Time
	EndDate           time.Time
	IsActive          bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type GetPromotionByIdResult struct {
	PromotionId       uuid.UUID
	Name              string
	Description       *string
	DiscountType      enum.DiscountType
	DiscountValue     int64
	TargetType        enum.PromotionTargetType
	CouponCode        *string
	MinOrderAmount    int64
	MaxDiscountAmount *int64
	UsageLimit        *int64
	PerUserLimit      *int64
	UsageCount        int64
	StartDate         time.Time
	EndDate           time.Time
	IsActive          bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type GetPromotionByCouponCodeResult struct {
	PromotionId       uuid.UUID
	Name              string
	Description       *string
	DiscountType      enum.DiscountType
	DiscountValue     int64
	TargetType        enum.PromotionTargetType
	CouponCode        *string
	MinOrderAmount    int64
	MaxDiscountAmount *int64
	UsageLimit        *int64
	PerUserLimit      *int64
	UsageCount        int64
	StartDate         time.Time
	EndDate           time.Time
	IsActive          bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type ListPromotionsResult struct {
	PromotionId       uuid.UUID
	Name              string
	Description       *string
	DiscountType      enum.DiscountType
	DiscountValue     int64
	TargetType        enum.PromotionTargetType
	CouponCode        *string
	MinOrderAmount    int64
	MaxDiscountAmount *int64
	UsageLimit        *int64
	PerUserLimit      *int64
	UsageCount        int64
	StartDate         time.Time
	EndDate           time.Time
	IsActive          bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type UpdatePromotionResult struct {
	PromotionId       uuid.UUID
	Name              string
	Description       *string
	DiscountType      enum.DiscountType
	DiscountValue     int64
	TargetType        enum.PromotionTargetType
	CouponCode        *string
	MinOrderAmount    int64
	MaxDiscountAmount *int64
	UsageLimit        *int64
	PerUserLimit      *int64
	UsageCount        int64
	StartDate         time.Time
	EndDate           time.Time
	IsActive          bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type GetActivePromotionsResult struct {
	PromotionId       uuid.UUID
	Name              string
	Description       *string
	DiscountType      enum.DiscountType
	DiscountValue     int64
	TargetType        enum.PromotionTargetType
	CouponCode        *string
	MinOrderAmount    int64
	MaxDiscountAmount *int64
	UsageLimit        *int64
	PerUserLimit      *int64
	UsageCount        int64
	StartDate         time.Time
	EndDate           time.Time
	IsActive          bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type GetActivePromotionsByProductIdResult struct {
	PromotionId       uuid.UUID
	Name              string
	Description       *string
	DiscountType      enum.DiscountType
	DiscountValue     int64
	TargetType        enum.PromotionTargetType
	CouponCode        *string
	MinOrderAmount    int64
	MaxDiscountAmount *int64
	UsageLimit        *int64
	PerUserLimit      *int64
	UsageCount        int64
	StartDate         time.Time
	EndDate           time.Time
	IsActive          bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type CountUserPromotionUsagesResult struct {
	Count int64
}

type CreatePromotionUsageResult struct {
	UsageId        uuid.UUID
	PromotionId    uuid.UUID
	UserId         uuid.UUID
	OrderId        uuid.UUID
	DiscountAmount int64
	CreatedAt      time.Time
}

type GetPromotionUsageStatsResult struct {
	TotalUses     int64
	TotalDiscount int64
}

type ListRecentPromotionUsagesResult struct {
	UsageId        uuid.UUID
	PromotionId    uuid.UUID
	UserId         uuid.UUID
	OrderId        uuid.UUID
	DiscountAmount int64
	CreatedAt      time.Time
}
