package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type CreatePromotionInput struct {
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
	ProductIds        []uuid.UUID
	CategoryIds       []uuid.UUID
}

type UpdatePromotionInput struct {
	PromotionId       uuid.UUID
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
	ProductIds        []uuid.UUID
	CategoryIds       []uuid.UUID
}

type GetPromotionByIdInput struct {
	PromotionId uuid.UUID
}

type ListPromotionsInput struct {
	PaginationRequest *grpcDto.PaginationRequest
	IsActive          *bool
	TargetType        *enum.PromotionTargetType
}

type DeletePromotionInput struct {
	PromotionId uuid.UUID
}

type GetPromotionUsageStatsInput struct {
	PromotionId uuid.UUID
}

type GetActivePromotionsInput struct {
	ProductId *uuid.UUID
}

type ValidatePromotionInput struct {
	CouponCode  *string
	PromotionId *uuid.UUID
	UserId      uuid.UUID
	Items       []*ValidatePromotionItemInput
}

type ValidatePromotionItemInput struct {
	ProductId uuid.UUID
	VariantId uuid.UUID
	Quantity  int64
	UnitPrice int64
}

type RecordPromotionUsageInput struct {
	PromotionId    uuid.UUID
	UserId         uuid.UUID
	OrderId        uuid.UUID
	DiscountAmount int64
}
