package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetActivePromotionsResponse struct {
	Promotions []*PromotionResponse `json:"promotions"`
}

type ValidatePromotionResponse struct {
	Valid          bool   `json:"valid"`
	PromotionId    string `json:"promotionId,omitempty"`
	DiscountAmount int64  `json:"discountAmount"`
	Message        string `json:"message"`
}

type ListPromotionsResponse struct {
	Promotions         []*PromotionResponse    `json:"promotions"`
	PaginationResponse *dto.PaginationResponse `json:"pagination"`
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
	TotalUses     int64                         `json:"totalUses"`
	TotalDiscount int64                         `json:"totalDiscount"`
	RecentUsages  []*PromotionUsageItemResponse `json:"recentUsages"`
}

type PromotionUsageItemResponse struct {
	UsageId        string     `json:"usageId"`
	PromotionId    string     `json:"promotionId"`
	UserId         string     `json:"userId"`
	OrderId        string     `json:"orderId"`
	DiscountAmount int64      `json:"discountAmount"`
	CreatedAt      *time.Time `json:"createdAt,omitempty"`
}

type PromotionResponse struct {
	PromotionId       string     `json:"promotionId"`
	Name              string     `json:"name"`
	Description       *string    `json:"description,omitempty"`
	DiscountType      string     `json:"discountType"`
	DiscountValue     int64      `json:"discountValue"`
	TargetType        string     `json:"targetType"`
	CouponCode        *string    `json:"couponCode,omitempty"`
	MinOrderAmount    int64      `json:"minOrderAmount"`
	MaxDiscountAmount *int64     `json:"maxDiscountAmount,omitempty"`
	UsageLimit        *int64     `json:"usageLimit,omitempty"`
	UsageCount        int64      `json:"usegeCount"`
	PerUserLimit      *int64     `json:"perUserLimit,omitempty"`
	StartDate         *time.Time `json:"startDate,omitempty"`
	EndDate           *time.Time `json:"endDate,omitempty"`
	IsActive          bool       `json:"isActive"`
	ProductIds        []string   `json:"productIds,omitempty"`
	CategoryIds       []string   `json:"categoryIds,omitempty"`
	CreatedAt         *time.Time `json:"createdAt,omitempty"`
	UpdatedAt         *time.Time `json:"updatedAt,omitempty"`
}
