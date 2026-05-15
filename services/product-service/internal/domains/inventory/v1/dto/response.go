package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1/enum"
	dto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type StockInfo struct {
	VariantId         uuid.UUID
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
	IsLowStock        bool
}

type CheckStockResultItem struct {
	VariantId     uuid.UUID
	Available     bool
	Stock         int64
	ReservedStock int64
	AllowPreOrder bool
}

type CheckStockResponse struct {
	AllAvailable bool
	Items        []*CheckStockResultItem
}

type GetStockInfoResponse struct {
	StockInfo *StockInfo
}

type UpdateStockResponse struct {
	StockInfo *StockInfo
}

type SetLowStockThresholdResponse struct {
	StockInfo *StockInfo
}

type SetAllowPreOrderResponse struct {
	StockInfo *StockInfo
}

type StockMovement struct {
	MovementId          uuid.UUID
	VariantId           uuid.UUID
	Type                enum.StockMovementType
	Delta               int64
	StockBefore         int64
	StockAfter          int64
	ReservedStockBefore int64
	ReservedStockAfter  int64
	OrderId             *uuid.UUID
	Note                *string
	CreatedAt           time.Time
}

type ListLowStockVariantsResponse struct {
	Items []*StockInfo
	*dto.PaginationResponse
}

type GetStockMovementsResponse struct {
	Movements []*StockMovement
	*dto.PaginationResponse
}
