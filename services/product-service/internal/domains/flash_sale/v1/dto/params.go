package dto

import (
	"time"

	flashSaleEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/enum"
	"github.com/google/uuid"
)

type CreateFlashSaleParams struct {
	Name        string
	Description *string
	StartTime   time.Time
	EndTime     time.Time
	Status      flashSaleEnumV1.FlashSaleStatus
}

type GetFlashSaleByIdParams struct {
	FlashSaleId uuid.UUID
}

type ListFlashSalesParams struct {
	Status *flashSaleEnumV1.FlashSaleStatus
	Offset int64
	Limit  int64
}

type CountFlashSalesParams struct {
	Status *flashSaleEnumV1.FlashSaleStatus
}

type UpdateFlashSaleParams struct {
	FlashSaleId uuid.UUID
	Name        *string
	Description *string
	StartTime   *time.Time
	EndTime     *time.Time
	IsActive    *bool
}

type DeleteFlashSaleParams struct {
	FlashSaleId uuid.UUID
}

type AddFlashSaleItemParams struct {
	FlashSaleId uuid.UUID
	VariantId   uuid.UUID
	FlashPrice  int64
	StockLimit  int64
}

type RemoveFlashSaleItemsParams struct {
	FlashSaleId uuid.UUID
}

type ListFlashSaleItemsByFlashSaleIdParams struct {
	FlashSaleId uuid.UUID
}

type GetFlashSalePricesByVariantIdsParams struct {
	VariantIds []uuid.UUID
}

type IncrementFlashSaleItemSoldCountParams struct {
	FlashSaleId uuid.UUID
	VariantId   uuid.UUID
	Quantity    int64
}
