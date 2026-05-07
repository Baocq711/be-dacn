package v1

import "github.com/google/uuid"

type ValidatePromotionItem struct {
	ProductId uuid.UUID
	VariantId uuid.UUID
	Quantity  int64
	UnitPrice int64
}

type ValidatePromotionRequest struct {
	CouponCode  *string
	PromotionId *uuid.UUID
	UserId      uuid.UUID
	Items       []*ValidatePromotionItem
}

type RecordPromotionUsageRequest struct {
	PromotionId    uuid.UUID
	UserId         uuid.UUID
	OrderId        uuid.UUID
	DiscountAmount int64
}
