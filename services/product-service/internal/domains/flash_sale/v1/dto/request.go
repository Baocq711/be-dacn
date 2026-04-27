package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type CreateFlashSaleRequest struct {
	Name        string                  `validate:"required,min=1,max=255" mod:"trim"`
	Description *string                 `validate:"omitempty,max=1000" mod:"trim"`
	StartTime   time.Time               `validate:"required"`
	EndTime     time.Time               `validate:"required"`
	Items       []*FlashSaleItemRequest `validate:"required,min=1,dive"`
}

type FlashSaleItemRequest struct {
	VariantId  string `validate:"required,uuidv7" mod:"trim"`
	FlashPrice int64  `validate:"required,min=1"`
	StockLimit int64  `validate:"required,min=1"`
}

type UpdateFlashSaleRequest struct {
	FlashSaleId string                  `validate:"required,uuidv7" mod:"trim"`
	Name        *string                 `validate:"omitempty,min=1,max=255" mod:"trim"`
	Description *string                 `validate:"omitempty,max=1000" mod:"trim"`
	StartTime   *string                 `validate:"omitempty"`
	EndTime     *string                 `validate:"omitempty"`
	IsActive    *bool                   `validate:"omitempty"`
	Items       []*FlashSaleItemRequest `validate:"omitempty,dive"`
}

type GetFlashSaleByIdRequest struct {
	FlashSaleId string `validate:"required,uuidv7" mod:"trim"`
}

type ListFlashSalesRequest struct {
	*dto.PaginationRequest
	Status *enum.FlashSaleStatus
}

type DeleteFlashSaleRequest struct {
	FlashSaleId string `validate:"required,uuidv7" mod:"trim"`
}

type GetFlashSalePricesRequest struct {
	VariantIds []string `validate:"required,min=1,dive,uuidv7"`
}

type IncrementFlashSaleItemSoldCountRequest struct {
	FlashSaleId string `validate:"required,uuidv7" mod:"trim"`
	VariantId   string `validate:"required,uuidv7" mod:"trim"`
	Quantity    int64  `validate:"required,min=1"`
	OrderId     string `validate:"omitempty,uuidv7" mod:"trim"`
}
