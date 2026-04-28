package dto

import (
	"time"

	flashSaleEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/enum"
	"github.com/google/uuid"
)

type CreateFlashSaleResult struct {
	FlashSaleId uuid.UUID
	Name        string
	Description *string
	StartTime   time.Time
	EndTime     time.Time
	Status      flashSaleEnumV1.FlashSaleStatus
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type GetFlashSaleByIdResult struct {
	FlashSaleId uuid.UUID
	Name        string
	Description *string
	StartTime   time.Time
	EndTime     time.Time
	Status      flashSaleEnumV1.FlashSaleStatus
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ListFlashSalesResult struct {
	FlashSaleId uuid.UUID
	Name        string
	Description *string
	StartTime   time.Time
	EndTime     time.Time
	Status      flashSaleEnumV1.FlashSaleStatus
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type UpdateFlashSaleResult struct {
	FlashSaleId uuid.UUID
	Name        string
	Description *string
	StartTime   time.Time
	EndTime     time.Time
	Status      flashSaleEnumV1.FlashSaleStatus
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type GetActiveFlashSalesResult struct {
	FlashSaleId uuid.UUID
	Name        string
	Description *string
	StartTime   time.Time
	EndTime     time.Time
	Status      flashSaleEnumV1.FlashSaleStatus
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type AddFlashSaleItemResult struct {
	FlashSaleItemId uuid.UUID
	FlashSaleId     uuid.UUID
	VariantId       uuid.UUID
	FlashPrice      int64
	OriginalPrice   int64
	StockLimit      int64
	SoldCount       int64
}

type ListFlashSaleItemsByFlashSaleIdResult struct {
	FlashSaleItemId uuid.UUID
	FlashSaleId     uuid.UUID
	VariantId       uuid.UUID
	FlashPrice      int64
	OriginalPrice   int64
	StockLimit      int64
	SoldCount       int64
}

type GetFlashSalePricesByVariantIdsResult struct {
	VariantId     uuid.UUID
	FlashPrice    int64
	OriginalPrice int64
	FlashSaleId   uuid.UUID
}
