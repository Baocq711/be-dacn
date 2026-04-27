package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type FlashSaleItem struct {
	FlashSaleItemId uuid.UUID
	VariantId       uuid.UUID
	FlashPrice      int64
	OriginalPrice   int64
	StockLimit      int64
	SoldCount       int64
}

type FlashSale struct {
	FlashSaleId uuid.UUID
	Name        string
	Description *string
	StartTime   time.Time
	EndTime     time.Time
	Status      enum.FlashSaleStatus
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Items       []*FlashSaleItem
}

type CreateFlashSaleResponse struct {
	FlashSale *FlashSale
}

type UpdateFlashSaleResponse struct {
	FlashSaleId uuid.UUID
	Name        *string
	Description *string
	StartTime   *time.Time
	EndTime     *time.Time
	IsActive    *bool
	Items       []*UpdateFlashSaleItem
}

type UpdateFlashSaleItem struct {
	FlashSaleItemId *string
	VariantId       uuid.UUID
	FlashPrice      int64
	StockLimit      int64
}

type GetFlashSaleByIdResponse struct {
	FlashSale *FlashSale
}

type ListFlashSalesResponse struct {
	FlashSales         []*FlashSale
	PaginationResponse *dto.PaginationResponse
}

type GetActiveFlashSalesResponse struct {
	FlashSales []*FlashSale
}

type FlashSalePriceItem struct {
	VariantId     uuid.UUID
	FlashPrice    int64
	OriginalPrice int64
	FlashSaleId   uuid.UUID
}

type GetFlashSalePricesResponse struct {
	Prices []*FlashSalePriceItem
}
