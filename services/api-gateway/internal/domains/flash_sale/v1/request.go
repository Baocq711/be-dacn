package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ListFlashSalesQuery struct {
	*dto.PaginationRequest
	Status *string `form:"status" validate:"omitempty"`
}

type CreateFlashSaleItemRequest struct {
	VariantId  string `json:"variantId" validate:"required,uuidv7"`
	FlashPrice int64  `json:"flashPrice" validate:"required,min=1"`
	StockLimit int64  `json:"stockLimit" validate:"required,min=1"`
}

type CreateFlashSaleRequest struct {
	Name        string                        `json:"name" validate:"required,min=1,max=255"`
	Description *string                       `json:"description,omitempty" validate:"omitempty,max=1000"`
	StartTime   time.Time                     `json:"startTime" validate:"required"`
	EndTime     time.Time                     `json:"endTime" validate:"required"`
	Items       []*CreateFlashSaleItemRequest `json:"items" validate:"required,min=1,dive"`
}

type GetFlashSaleByIdUri struct {
	FlashSaleId string `uri:"flashSaleId" validate:"required,uuidv7"`
}

type UpdateFlashSaleUri struct {
	FlashSaleId string `uri:"flashSaleId" validate:"required,uuidv7"`
}

type UpdateFlashSaleItemRequest struct {
	FlashSaleItemId *string `json:"flashSaleItemId,omitempty" validate:"omitempty,uuidv7"`
	VariantId       string  `json:"variantId" validate:"required,uuidv7"`
	FlashPrice      int64   `json:"flashPrice" validate:"required,min=1"`
	StockLimit      int64   `json:"stockLimit" validate:"required,min=1"`
}

type UpdateFlashSaleRequest struct {
	Name        *string                       `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Description *string                       `json:"description,omitempty" validate:"omitempty,max=1000"`
	StartTime   *string                       `json:"startTime,omitempty" validate:"omitempty"`
	EndTime     *string                       `json:"endTime,omitempty" validate:"omitempty"`
	IsActive    *bool                         `json:"isActive,omitempty" validate:"omitempty"`
	Items       []*UpdateFlashSaleItemRequest `json:"items" validate:"omitempty,dive"`
}

type UpdateFlashSaleMapperRequest struct {
	FlashSaleId string
	Request     UpdateFlashSaleRequest
}

type DeleteFlashSaleUri struct {
	FlashSaleId string `uri:"flashSaleId" validate:"required,uuidv7"`
}
