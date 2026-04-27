package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetActivePromotionsInput struct {
	ProductId *string
}

type GetActivePromotionsResult struct {
	Promotions []*Promotion
}

type ValidatePromotionInput struct {
	CouponCode  *string
	PromotionId *string
	UserId      string
	Items       []*ValidatePromotionItemInput
}

type ValidatePromotionItemInput struct {
	ProductId string
	VariantId string
	Quantity  int64
	UnitPrice int64
}

type ValidatePromotionResult struct {
	Valid          bool
	Promotion      *Promotion
	DiscountAmount int64
	FinalAmount    int64
	Message        *string
}

type ListPromotionsInput struct {
	*dto.PaginationRequest
	IsActive   *bool
	TargetType *string
}

type ListPromotionsResult struct {
	Promotions         []*Promotion
	PaginationResponse *dto.PaginationResponse
}

type CreatePromotionInput struct {
	Name              string
	Description       *string
	DiscountType      string
	DiscountValue     int64
	TargetType        string
	CouponCode        *string
	MinOrderAmount    *int64
	MaxDiscountAmount *int64
	UsageLimit        *int64
	PerUserLimit      *int64
	StartDate         time.Time
	EndDate           time.Time
	ProductIds        []string
	CategoryIds       []string
}

type CreatePromotionResult struct {
	Promotion *Promotion
}

type GetPromotionByIdInput struct {
	PromotionId string
}

type GetPromotionByIdResult struct {
	Promotion *Promotion
}

type UpdatePromotionInput struct {
	PromotionId       string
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
	ProductIds        []string
	CategoryIds       []string
}

type UpdatePromotionResult struct {
	Promotion *Promotion
}

type DeletePromotionInput struct {
	PromotionId string
}

type GetPromotionUsageStatsInput struct {
	PromotionId string
}

type GetPromotionUsageStatsResult struct {
	TotalUses     int64
	TotalDiscount int64
	RecentUsages  []*PromotionUsageItem
}

type PromotionUsageItem struct {
	UsageId        string
	PromotionId    string
	UserId         string
	OrderId        string
	DiscountAmount int64
	CreatedAt      *time.Time
}

type Promotion struct {
	PromotionId       string
	Name              string
	Description       *string
	DiscountType      string
	DiscountValue     int64
	TargetType        string
	CouponCode        *string
	MinOrderAmount    *int64
	MaxDiscountAmount *int64
	UsageLimit        *int64
	UsedCount         int64
	PerUserLimit      *int64
	StartDate         *time.Time
	EndDate           *time.Time
	IsActive          bool
	ProductIds        []string
	CategoryIds       []string
	CreatedAt         *time.Time
	UpdatedAt         *time.Time
}
