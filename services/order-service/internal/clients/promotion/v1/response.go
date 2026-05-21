package v1

import "github.com/google/uuid"

type ValidatePromotionResponse struct {
	PromotionId    *uuid.UUID
	DiscountAmount int64
}
