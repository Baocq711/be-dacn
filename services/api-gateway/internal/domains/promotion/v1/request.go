package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetActivePromotionsQuery struct {
	ProductId *string `form:"productId" validate:"omitempty,uuidv7"`
}

type GetActivePromotionsRequest struct {
	Query GetActivePromotionsQuery
}

type ValidatePromotionItemBody struct {
	ProductId string `json:"productId" validate:"required,uuidv7"`
	VariantId string `json:"variantId" validate:"required,uuidv7"`
	Quantity  int64  `json:"quantity" validate:"required,min=1"`
	UnitPrice int64  `json:"unitPrice" validate:"required,min=0"`
}

type ValidatePromotionBody struct {
	CouponCode  *string                      `json:"couponCode,omitempty" validate:"omitempty,min=1,max=255"`
	PromotionId *string                      `json:"promotionId,omitempty" validate:"omitempty,uuidv7"`
	UserId      string                       `json:"userId" validate:"required,uuidv7"`
	Items       []*ValidatePromotionItemBody `json:"items" validate:"required,min=1,dive"`
}

type ValidatePromotionRequest struct {
	Body ValidatePromotionBody
}

type ListPromotionsQuery struct {
	*dto.PaginationRequest
	IsActive   *bool   `form:"isActive" validate:"omitempty"`
	TargetType *string `form:"targetType" validate:"omitempty,oneof=product order category"`
}

type ListPromotionsRequest struct {
	Query ListPromotionsQuery
}

type CreatePromotionBody struct {
	Name              string    `json:"name" validate:"required,min=1,max=255"`
	Description       *string   `json:"description,omitempty" validate:"omitempty,max=1000"`
	DiscountType      string    `json:"discountType" validate:"required,oneof=percentage fixed_amount"`
	DiscountValue     int64     `json:"discountValue" validate:"required,min=1"`
	TargetType        string    `json:"targetType" validate:"required,oneof=product order category"`
	CouponCode        *string   `json:"couponCode,omitempty" validate:"omitempty,min=1,max=255"`
	MinOrderAmount    int64     `json:"minOrderAmount" validate:"min=0"`
	MaxDiscountAmount *int64    `json:"maxDiscountAmount,omitempty" validate:"omitempty,min=1"`
	UsageLimit        *int64    `json:"usageLimit,omitempty" validate:"omitempty,min=1"`
	PerUserLimit      *int64    `json:"perUserLimit,omitempty" validate:"omitempty,min=1"`
	StartDate         time.Time `json:"startDate" validate:"required"`
	EndDate           time.Time `json:"endDate" validate:"required"`
	ProductIds        []string  `json:"productIds" validate:"omitempty,dive,uuidv7"`
	CategoryIds       []string  `json:"categoryIds" validate:"omitempty,dive,uuidv7"`
}

type CreatePromotionRequest struct {
	Body CreatePromotionBody
}

type GetPromotionByIdUri struct {
	PromotionId string `uri:"promotionId" validate:"required,uuidv7"`
}

type GetPromotionByIdRequest struct {
	Uri GetPromotionByIdUri
}

type UpdatePromotionUri struct {
	PromotionId string `uri:"promotionId" validate:"required,uuidv7"`
}

type UpdatePromotionBody struct {
	Name              *string    `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Description       *string    `json:"description,omitempty" validate:"omitempty,max=1000"`
	DiscountValue     *int64     `json:"discountValue,omitempty" validate:"omitempty,min=1"`
	MinOrderAmount    *int64     `json:"minOrderAmount,omitempty" validate:"omitempty,min=0"`
	MaxDiscountAmount *int64     `json:"maxDiscountAmount,omitempty" validate:"omitempty,min=1"`
	UsageLimit        *int64     `json:"usageLimit,omitempty" validate:"omitempty,min=1"`
	PerUserLimit      *int64     `json:"perUserLimit,omitempty" validate:"omitempty,min=1"`
	StartDate         *time.Time `json:"startDate,omitempty" validate:"omitempty"`
	EndDate           *time.Time `json:"endDate,omitempty" validate:"omitempty"`
	IsActive          *bool      `json:"isActive,omitempty" validate:"omitempty"`
	ProductIds        []string   `json:"productIds" validate:"omitempty,dive,uuidv7"`
	CategoryIds       []string   `json:"categoryIds" validate:"omitempty,dive,uuidv7"`
}

type UpdatePromotionRequest struct {
	Uri  UpdatePromotionUri
	Body UpdatePromotionBody
}

type DeletePromotionUri struct {
	PromotionId string `uri:"promotionId" validate:"required,uuidv7"`
}

type DeletePromotionRequest struct {
	Uri DeletePromotionUri
}

type GetPromotionUsageStatsUri struct {
	PromotionId string `uri:"promotionId" validate:"required,uuidv7"`
}

type GetPromotionUsageStatsRequest struct {
	Uri GetPromotionUsageStatsUri
}
