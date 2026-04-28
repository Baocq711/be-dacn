package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetActiveFlashSalesRequest struct{}

type ListFlashSalesQuery struct {
	*dto.PaginationRequest
	Status *string `form:"status" validate:"omitempty,oneof=scheduled active ended"`
}

type ListFlashSalesRequest struct {
	Query ListFlashSalesQuery
}

type CreateFlashSaleItemBody struct {
	VariantId  string `json:"variantId" validate:"required,uuidv7"`
	FlashPrice int64  `json:"flashPrice" validate:"gt=0"`
	StockLimit int64  `json:"stockLimit" validate:"gt=0"`
}

type CreateFlashSaleBody struct {
	Name        string                     `json:"name" validate:"required,min=1,max=255"`
	Description *string                    `json:"description,omitempty" validate:"omitempty,max=1000"`
	StartTime   time.Time                  `json:"startTime" validate:"required"`
	EndTime     time.Time                  `json:"endTime" validate:"required"`
	Items       []*CreateFlashSaleItemBody `json:"items" validate:"required,min=1,dive"`
}

type CreateFlashSaleRequest struct {
	Body CreateFlashSaleBody
}

type GetFlashSaleByIdUri struct {
	FlashSaleId string `uri:"flashSaleId" validate:"required,uuidv7"`
}

type GetFlashSaleByIdRequest struct {
	Uri GetFlashSaleByIdUri
}

type UpdateFlashSaleUri struct {
	FlashSaleId string `uri:"flashSaleId" validate:"required,uuidv7"`
}

type UpdateFlashSaleItemBody struct {
	FlashSaleItemId *string `json:"flashSaleItemId,omitempty" validate:"omitempty,uuidv7"`
	VariantId       string  `json:"variantId" validate:"required,uuidv7"`
	FlashPrice      int64   `json:"flashPrice" validate:"gt=0"`
	StockLimit      int64   `json:"stockLimit" validate:"gt=0"`
}

type UpdateFlashSaleBody struct {
	Name        *string                    `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Description *string                    `json:"description,omitempty" validate:"omitempty,max=1000"`
	StartTime   *string                    `json:"startTime,omitempty" validate:"omitempty"`
	EndTime     *string                    `json:"endTime,omitempty" validate:"omitempty"`
	IsActive    *bool                      `json:"isActive,omitempty" validate:"omitempty"`
	Items       []*UpdateFlashSaleItemBody `json:"items" validate:"omitempty,dive"`
}

type UpdateFlashSaleRequest struct {
	Uri  UpdateFlashSaleUri
	Body UpdateFlashSaleBody
}

type DeleteFlashSaleUri struct {
	FlashSaleId string `uri:"flashSaleId" validate:"required,uuidv7"`
}

type DeleteFlashSaleRequest struct {
	Uri DeleteFlashSaleUri
}
