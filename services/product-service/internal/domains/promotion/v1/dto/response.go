package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type Promotion struct {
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
	ProductIds        []string
	CategoryIds       []string
}

type CreatePromotionResponse struct {
	Promotion *Promotion
}

type UpdatePromotionResponse struct {
	Promotion *Promotion
}

type GetPromotionByIdResponse struct {
	Promotion *Promotion
}

type ListPromotionsResponse struct {
	Promotions         []*Promotion
	PaginationResponse *grpcDto.PaginationResponse
}

type GetActivePromotionsResponse struct {
	Promotions []*Promotion
}

type ValidatePromotionResponse struct {
	Valid          bool
	PromotionId    string
	DiscountAmount int64
	Message        string
}

type RecordPromotionUsageResponse struct {
	Success bool
}

type PromotionUsageItem struct {
	UsageId        uuid.UUID
	PromotionId    uuid.UUID
	UserId         uuid.UUID
	OrderId        uuid.UUID
	DiscountAmount int64
	CreatedAt      time.Time
}

type GetPromotionUsageStatsResponse struct {
	TotalUses     int64
	TotalDiscount int64
	RecentUsages  []*PromotionUsageItem
}
