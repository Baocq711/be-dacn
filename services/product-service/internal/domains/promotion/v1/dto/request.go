package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type CreatePromotionRequest struct {
	Name              string                   `validate:"required,min=1,max=255" mod:"trim"`
	Description       *string                  `validate:"omitempty,max=1000" mod:"trim"`
	DiscountType      enum.DiscountType        `validate:"required,oneof=1 2"`
	DiscountValue     int64                    `validate:"gt=0"`
	TargetType        enum.PromotionTargetType `validate:"required,oneof=1 2 3"`
	CouponCode        *string                  `validate:"omitempty,min=1,max=50" mod:"trim"`
	MinOrderAmount    int64                    `validate:"gte=0"`
	MaxDiscountAmount *int64                   `validate:"omitempty,gt=0"`
	UsageLimit        *int64                   `validate:"omitempty,gt=0"`
	PerUserLimit      *int64                   `validate:"omitempty,gt=0"`
	StartDate         time.Time                `validate:"required"`
	EndDate           time.Time                `validate:"required"`
	ProductIds        []string                 `validate:"omitempty,dive,uuidv7" mod:"dive,trim"`
	CategoryIds       []string                 `validate:"omitempty,dive,uuidv7" mod:"dive,trim"`
}

type UpdatePromotionRequest struct {
	PromotionId       string     `validate:"required,uuidv7" mod:"trim"`
	Name              *string    `validate:"omitempty,min=1,max=255" mod:"trim"`
	Description       *string    `validate:"omitempty,max=1000" mod:"trim"`
	DiscountValue     *int64     `validate:"omitempty,gt=0"`
	MinOrderAmount    *int64     `validate:"omitempty,gte=0"`
	MaxDiscountAmount *int64     `validate:"omitempty,gt=0"`
	UsageLimit        *int64     `validate:"omitempty,gt=0"`
	PerUserLimit      *int64     `validate:"omitempty,gt=0"`
	StartDate         *time.Time `validate:"omitempty"`
	EndDate           *time.Time `validate:"omitempty"`
	IsActive          *bool      `validate:"omitempty"`
	ProductIds        []string   `validate:"omitempty,dive,uuidv7" mod:"dive,trim"`
	CategoryIds       []string   `validate:"omitempty,dive,uuidv7" mod:"dive,trim"`
}

type GetPromotionByIdRequest struct {
	PromotionId string `validate:"required,uuidv7" mod:"trim"`
}

type ListPromotionsRequest struct {
	PaginationRequest *grpcDto.PaginationRequest
	IsActive          *bool                     `validate:"omitempty"`
	TargetType        *enum.PromotionTargetType `validate:"omitempty,oneof=1 2 3"`
}

type DeletePromotionRequest struct {
	PromotionId string `validate:"required,uuidv7" mod:"trim"`
}

type GetPromotionUsageStatsRequest struct {
	PromotionId string `validate:"required,uuidv7" mod:"trim"`
}

type GetActivePromotionsRequest struct {
	ProductId *string `validate:"omitempty,uuidv7" mod:"trim"`
}

type ValidatePromotionRequest struct {
	CouponCode  *string                         `validate:"omitempty,min=1" mod:"trim"`
	PromotionId *string                         `validate:"omitempty,uuidv7" mod:"trim"`
	UserId      string                          `validate:"required,uuidv7" mod:"trim"`
	Items       []*ValidatePromotionItemRequest `validate:"required,min=1,dive"`
}

type ValidatePromotionItemRequest struct {
	ProductId string `validate:"required,uuidv7" mod:"trim"`
	VariantId string `validate:"required,uuidv7" mod:"trim"`
	Quantity  int64  `validate:"gt=0"`
	UnitPrice int64  `validate:"gte=0"`
}

type RecordPromotionUsageRequest struct {
	PromotionId    string `validate:"required,uuidv7" mod:"trim"`
	UserId         string `validate:"required,uuidv7" mod:"trim"`
	OrderId        string `validate:"required,uuidv7" mod:"trim"`
	DiscountAmount int64  `validate:"gt=0"`
}
