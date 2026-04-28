package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type CheckStockResponse struct {
	AllAvailable bool                            `json:"allAvailable"`
	Items        []*CheckStockResultItemResponse `json:"items"`
}

type CheckStockResultItemResponse struct {
	VariantId     string `json:"variantId"`
	Available     bool   `json:"available"`
	Stock         int64  `json:"stock"`
	ReservedStock int64  `json:"reservedStock"`
	AllowPreOrder bool   `json:"allowPreOrder"`
}

type GetStockInfoResponse struct {
	StockInfo *StockInfoResponse `json:"stockInfo"`
}

type UpdateStockResponse struct {
	StockInfo *StockInfoResponse `json:"stockInfo"`
}

type SetLowStockThresholdResponse struct {
	StockInfo *StockInfoResponse `json:"stockInfo"`
}

type SetAllowPreOrderResponse struct {
	StockInfo *StockInfoResponse `json:"stockInfo"`
}

type ListLowStockVariantsResponse struct {
	Items              []*StockInfoResponse    `json:"items"`
	PaginationResponse *dto.PaginationResponse `json:"paginationResponse"`
}

type GetStockMovementsResponse struct {
	Movements          []*StockMovementResponse `json:"movements"`
	PaginationResponse *dto.PaginationResponse  `json:"paginationResponse"`
}

type StockInfoResponse struct {
	VariantId         string `json:"variantId"`
	Stock             int64  `json:"stock"`
	ReservedStock     int64  `json:"reservedStock"`
	LowStockThreshold int64  `json:"lowStockThreshold"`
	AllowPreOrder     bool   `json:"allowPreOrder"`
	IsLowStock        bool   `json:"isLowStock"`
}

type StockMovementResponse struct {
	MovementId          string     `json:"id"`
	VariantId           string     `json:"variantId"`
	Type                string     `json:"type"`
	Delta               int64      `json:"delta"`
	StockBefore         int64      `json:"stockBefore"`
	StockAfter          int64      `json:"stockAfter"`
	ReservedStockBefore int64      `json:"reservedStockBefore"`
	ReservedStockAfter  int64      `json:"reservedStockAfter"`
	OrderId             *string    `json:"orderId,omitempty"`
	Note                *string    `json:"note,omitempty"`
	CreatedAt           *time.Time `json:"createdAt,omitempty"`
}
