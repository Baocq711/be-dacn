package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type CreatePromotionRequest struct {
	Name              string                   `field:"name" validate:"required,min=1,max=255" mod:"trim"`
	Description       *string                  `field:"description" validate:"omitempty,max=1000" mod:"trim"`
	DiscountType      enum.DiscountType        `field:"discountType" validate:"required,oneof=1 2"`
	DiscountValue     int64                    `field:"discountValue" validate:"gt=0"`
	TargetType        enum.PromotionTargetType `field:"targetType" validate:"required,oneof=1 2 3"`
	CouponCode        *string                  `field:"couponCode" validate:"omitempty,min=1,max=50" mod:"trim"`
	MinOrderAmount    int64                    `field:"minOrderAmount" validate:"gte=0"`
	MaxDiscountAmount *int64                   `field:"maxDiscountAmount" validate:"omitempty,gt=0"`
	UsageLimit        *int64                   `field:"usageLimit" validate:"omitempty,gt=0"`
	PerUserLimit      *int64                   `field:"perUserLimit" validate:"omitempty,gt=0"`
	StartDate         time.Time                `field:"startDate" validate:"required"`
	EndDate           time.Time                `field:"endDate" validate:"required"`
	ProductIds        []string                 `field:"productIds" validate:"omitempty,dive,uuidv7" mod:"dive,trim"`
	CategoryIds       []string                 `field:"categoryIds" validate:"omitempty,dive,uuidv7" mod:"dive,trim"`
}

type UpdatePromotionRequest struct {
	PromotionId       string     `field:"promotionId" validate:"required,uuidv7" mod:"trim"`
	Name              *string    `field:"name" validate:"omitempty,min=1,max=255" mod:"trim"`
	Description       *string    `field:"description" validate:"omitempty,max=1000" mod:"trim"`
	DiscountValue     *int64     `field:"discountValue" validate:"omitempty,gt=0"`
	MinOrderAmount    *int64     `field:"minOrderAmount" validate:"omitempty,gte=0"`
	MaxDiscountAmount *int64     `field:"maxDiscountAmount" validate:"omitempty,gt=0"`
	UsageLimit        *int64     `field:"usageLimit" validate:"omitempty,gt=0"`
	PerUserLimit      *int64     `field:"perUserLimit" validate:"omitempty,gt=0"`
	StartDate         *time.Time `field:"startDate" validate:"omitempty"`
	EndDate           *time.Time `field:"endDate" validate:"omitempty"`
	IsActive          *bool      `field:"isActive" validate:"omitempty"`
	ProductIds        []string   `field:"productIds" validate:"omitempty,dive,uuidv7" mod:"dive,trim"`
	CategoryIds       []string   `field:"categoryIds" validate:"omitempty,dive,uuidv7" mod:"dive,trim"`
}

type GetPromotionByIdRequest struct {
	PromotionId string `field:"promotionId" validate:"required,uuidv7" mod:"trim"`
}

type ListPromotionsRequest struct {
	PaginationRequest *grpcDto.PaginationRequest `field:"paginationRequest"`
	IsActive          *bool                      `field:"isActive" validate:"omitempty"`
	TargetType        *enum.PromotionTargetType  `field:"targetType" validate:"omitempty,oneof=1 2 3"`
}

type DeletePromotionRequest struct {
	PromotionId string `field:"promotionId" validate:"required,uuidv7" mod:"trim"`
}

type GetPromotionUsageStatsRequest struct {
	PromotionId string `field:"promotionId" validate:"required,uuidv7" mod:"trim"`
}

type GetActivePromotionsRequest struct {
	ProductId *string `field:"productId" validate:"omitempty,uuidv7" mod:"trim"`
}

type ValidatePromotionRequest struct {
	CouponCode  *string                         `field:"couponCode" validate:"omitempty,min=1" mod:"trim"`
	PromotionId *string                         `field:"promotionId" validate:"omitempty,uuidv7" mod:"trim"`
	UserId      string                          `field:"userId" validate:"required,uuidv7" mod:"trim"`
	Items       []*ValidatePromotionItemRequest `field:"items" validate:"required,min=1,dive"`
}

type ValidatePromotionItemRequest struct {
	ProductId string `field:"productId" validate:"required,uuidv7" mod:"trim"`
	VariantId string `field:"variantId" validate:"required,uuidv7" mod:"trim"`
	Quantity  int64  `field:"quantity" validate:"gt=0"`
	UnitPrice int64  `field:"unitPrice" validate:"gte=0"`
}

type RecordPromotionUsageRequest struct {
	PromotionId    string `field:"promotionId" validate:"required,uuidv7" mod:"trim"`
	UserId         string `field:"userId" validate:"required,uuidv7" mod:"trim"`
	OrderId        string `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	DiscountAmount int64  `field:"discountAmount" validate:"gt=0"`
}
