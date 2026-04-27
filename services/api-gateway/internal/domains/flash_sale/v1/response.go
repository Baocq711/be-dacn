package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetActiveFlashSalesResponse struct {
	FlashSales []*FlashSaleResponse `json:"flashSales"`
}

type ListFlashSalesResponse struct {
	FlashSales         []*FlashSaleResponse    `json:"flashSales"`
	PaginationResponse *dto.PaginationResponse `json:"paginationResponse"`
}

type CreateFlashSaleResponse struct {
	FlashSale *FlashSaleResponse `json:"flashSale"`
}

type GetFlashSaleByIdResponse struct {
	FlashSale *FlashSaleResponse `json:"flashSale"`
}

type UpdateFlashSaleResponse struct {
	FlashSaleId string
	Name        *string
	Description *string
	StartTime   *time.Time
	EndTime     *time.Time
	IsActive    *bool
	Items       []*UpdateFlashSaleResponse_FlashSaleItem
}

type FlashSaleResponse struct {
	FlashSaleId string                   `json:"id"`
	Name        string                   `json:"name"`
	Description *string                  `json:"description,omitempty"`
	StartTime   *time.Time               `json:"startTime,omitempty"`
	EndTime     *time.Time               `json:"endTime,omitempty"`
	Status      string                   `json:"status"`
	IsActive    bool                     `json:"isActive"`
	Items       []*FlashSaleItemResponse `json:"items,omitempty"`
	CreatedAt   *time.Time               `json:"createdAt,omitempty"`
	UpdatedAt   *time.Time               `json:"updatedAt,omitempty"`
}

type FlashSaleItemResponse struct {
	FlashSaleItemId string `json:"id"`
	VariantId       string `json:"variantId"`
	FlashPrice      int64  `json:"flashPrice"`
	StockLimit      int64  `json:"stockLimit"`
	OriginalPrice   int64  `json:"originalPrice"`
	SoldCount       int64  `json:"soldCount"`
}
