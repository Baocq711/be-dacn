package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	"github.com/google/uuid"
)

type CreatePromotionParams struct {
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
	StartDate         time.Time
	EndDate           time.Time
	PromotionId       *uuid.UUID
}

type GetPromotionByIdParams struct {
	PromotionId uuid.UUID
}

type GetPromotionByCouponCodeParams struct {
	CouponCode *string
}

type ListPromotionsParams struct {
	Search     *string
	IsActive   *bool
	TargetType *enum.PromotionTargetType
	Offset     int64
	Limit      int64
}

type CountPromotionsParams struct {
	Search     *string
	IsActive   *bool
	TargetType *enum.PromotionTargetType
}

type UpdatePromotionParams struct {
	Name              *string
	Description       *string
	DiscountValue     *int64
	MinOrderAmount    *int64
	MaxDiscountAmount *int64
	UsageLimit        *int64
	PerUserLimit      *int64
	StartDate         *time.Time
	EndDate           *time.Time
	IsActive          *bool
	PromotionId       uuid.UUID
}

type DeletePromotionParams struct {
	PromotionId uuid.UUID
}

type CheckPromotionExistsParams struct {
	PromotionId uuid.UUID
}

type GetActivePromotionsByProductIdParams struct {
	ProductId uuid.UUID
}

type IncrementPromotionUsageCountParams struct {
	PromotionId uuid.UUID
}

type AddPromotionProductParams struct {
	PromotionId uuid.UUID
	ProductId   uuid.UUID
}

type RemovePromotionProductsParams struct {
	PromotionId uuid.UUID
}

type ListProductIdsByPromotionIdParams struct {
	PromotionId uuid.UUID
}

type CheckPromotionAppliesToProductParams struct {
	PromotionId uuid.UUID
	ProductId   uuid.UUID
}

type CreatePromotionUsageParams struct {
	PromotionId    uuid.UUID
	UserId         uuid.UUID
	OrderId        uuid.UUID
	DiscountAmount int64
}

type ReservePromotionUsageParams struct {
	PromotionId    uuid.UUID
	UserId         uuid.UUID
	OrderId        uuid.UUID
	DiscountAmount int64
}

type GetPromotionUsageStatsParams struct {
	PromotionId uuid.UUID
}

type ListRecentPromotionUsagesParams struct {
	PromotionId uuid.UUID
}

type CountUserPromotionUsagesParams struct {
	PromotionId uuid.UUID
	UserId      uuid.UUID
}

type AddPromotionCategoryParams struct {
	PromotionId uuid.UUID
	CategoryId  uuid.UUID
}

type RemovePromotionCategoriesParams struct {
	PromotionId uuid.UUID
}

type ListCategoryIdsByPromotionIdParams struct {
	PromotionId uuid.UUID
}

type CheckPromotionAppliesToCategoryParams struct {
	PromotionId uuid.UUID
	ProductId   uuid.UUID
}
