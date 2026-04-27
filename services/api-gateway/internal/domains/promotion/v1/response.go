package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetActivePromotionsResponse struct {
	Promotions []*PromotionResponse `json:"promotions"`
}

type ValidatePromotionResponse struct {
	Valid          bool               `json:"valid"`
	Promotion      *PromotionResponse `json:"promotion,omitempty"`
	DiscountAmount int64              `json:"discountAmount"`
	FinalAmount    int64              `json:"finalAmount"`
	Message        *string            `json:"message,omitempty"`
}

type ListPromotionsResponse struct {
	Promotions         []*PromotionResponse    `json:"promotions"`
	PaginationResponse *dto.PaginationResponse `json:"paginationResponse"`
}

type CreatePromotionResponse struct {
	Promotion *PromotionResponse `json:"promotion"`
}

type GetPromotionByIdResponse struct {
	Promotion *PromotionResponse `json:"promotion"`
}

type UpdatePromotionResponse struct {
	Promotion *PromotionResponse `json:"promotion"`
}

type GetPromotionUsageStatsResponse struct {
	PromotionId         string `json:"promotionId"`
	TotalUsage          int64  `json:"totalUsage"`
	TotalDiscountAmount int64  `json:"totalDiscountAmount"`
	UniqueUsers         int64  `json:"uniqueUsers"`
	RemainingUsage      *int64 `json:"remainingUsage,omitempty"`
}

type PromotionResponse struct {
	PromotionId       string     `json:"id"`
	Name              string     `json:"name"`
	Description       *string    `json:"description,omitempty"`
	DiscountType      string     `json:"discountType"`
	DiscountValue     int64      `json:"discountValue"`
	TargetType        string     `json:"targetType"`
	CouponCode        *string    `json:"couponCode,omitempty"`
	MinOrderAmount    *int64     `json:"minOrderAmount,omitempty"`
	MaxDiscountAmount *int64     `json:"maxDiscountAmount,omitempty"`
	UsageLimit        *int64     `json:"usageLimit,omitempty"`
	UsedCount         int64      `json:"usedCount"`
	PerUserLimit      *int64     `json:"perUserLimit,omitempty"`
	StartDate         *time.Time `json:"startDate,omitempty"`
	EndDate           *time.Time `json:"endDate,omitempty"`
	IsActive          bool       `json:"isActive"`
	ProductIds        []string   `json:"productIds,omitempty"`
	CategoryIds       []string   `json:"categoryIds,omitempty"`
	CreatedAt         *time.Time `json:"createdAt,omitempty"`
	UpdatedAt         *time.Time `json:"updatedAt,omitempty"`
}
