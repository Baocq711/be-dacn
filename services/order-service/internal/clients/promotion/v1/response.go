package v1

import "github.com/google/uuid"

type ValidatePromotionResponse struct {
	Valid          bool
	PromotionId    *uuid.UUID
	DiscountAmount int64
	Message        string
}
