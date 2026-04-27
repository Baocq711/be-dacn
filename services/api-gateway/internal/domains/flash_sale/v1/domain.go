package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetActiveFlashSalesInput struct{}

type GetActiveFlashSalesResult struct {
	FlashSales []*FlashSale
}

type ListFlashSalesInput struct {
	*dto.PaginationRequest
	Status *string
}

type ListFlashSalesResult struct {
	FlashSales         []*FlashSale
	PaginationResponse *dto.PaginationResponse
}

type CreateFlashSaleInput struct {
	Name        string
	Description *string
	StartTime   time.Time
	EndTime     time.Time
	Items       []*CreateFlashSaleItemInput
}

type CreateFlashSaleResult struct {
	FlashSale *FlashSale
}

type GetFlashSaleByIdInput struct {
	FlashSaleId string
}

type GetFlashSaleByIdResult struct {
	FlashSale *FlashSale
}

type UpdateFlashSaleInput struct {
	FlashSaleId string
	Name        *string
	Description *string
	StartTime   *string
	EndTime     *string
	IsActive    *bool
	Items       []*UpdateFlashSaleItemInput
}

type UpdateFlashSaleResult struct {
	FlashSaleId string
	Name        *string
	Description *string
	StartTime   *time.Time
	EndTime     *time.Time
	IsActive    *bool
	Items       []*UpdateFlashSaleResponse_FlashSaleItem
}

type UpdateFlashSaleResponse_FlashSaleItem struct {
	FlashSaleItemId *string
	VariantId       string
	FlashPrice      int64
	StockLimit      int64
}

type DeleteFlashSaleInput struct {
	FlashSaleId string
}

type CreateFlashSaleItemInput struct {
	VariantId  string
	FlashPrice int64
	StockLimit int64
}

type UpdateFlashSaleItemInput struct {
	FlashSaleItemId *string
	VariantId       string
	FlashPrice      int64
	StockLimit      int64
}

type FlashSale struct {
	FlashSaleId string
	Name        string
	Description *string
	StartTime   *time.Time
	EndTime     *time.Time
	Status      string
	IsActive    bool
	Items       []*FlashSaleItem
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
}

type FlashSaleItem struct {
	FlashSaleItemId string
	VariantId       string
	FlashPrice      int64
	StockLimit      int64
	OriginalPrice   int64
	SoldCount       int64
}
