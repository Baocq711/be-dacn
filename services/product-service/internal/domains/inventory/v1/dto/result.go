package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1/enum"
	"github.com/google/uuid"
)

type StockMutationResult struct {
	VariantId     uuid.UUID
	Stock         int64
	ReservedStock int64
}

type GetVariantStockInfoResult struct {
	VariantId         uuid.UUID
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type UpdateVariantStockResult struct {
	VariantId         uuid.UUID
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type SetLowStockThresholdResult struct {
	VariantId         uuid.UUID
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type SetAllowPreOrderResult struct {
	VariantId         uuid.UUID
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type ListLowStockVariantsResult struct {
	VariantId         uuid.UUID
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type InsertStockMovementResult struct {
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

type ListStockMovementsByVariantIdResult struct {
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
