package dto

import (
	"github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1/enum"
	"github.com/google/uuid"
)

type ReserveStockParams struct {
	Delta     int64
	VariantId uuid.UUID
}

type ReleaseStockParams struct {
	Delta     int64
	VariantId uuid.UUID
}

type DeductStockParams struct {
	Delta     int64
	VariantId uuid.UUID
}

type ReturnStockParams struct {
	Delta     int64
	VariantId uuid.UUID
}

type GetVariantStockInfoParams struct {
	VariantId uuid.UUID
}

type UpdateVariantStockParams struct {
	Stock     int64
	VariantId uuid.UUID
}

type SetLowStockThresholdParams struct {
	Threshold int64
	VariantId uuid.UUID
}

type SetAllowPreOrderParams struct {
	Allow     bool
	VariantId uuid.UUID
}

type ListLowStockVariantsParams struct {
	Offset int64
	Limit  int64
}

type InsertStockMovementParams struct {
	VariantId           uuid.UUID
	Type                enum.StockMovementType
	Delta               int64
	StockBefore         int64
	StockAfter          int64
	ReservedStockBefore int64
	ReservedStockAfter  int64
	OrderId             *uuid.UUID
	Note                *string
}

type ListStockMovementsByVariantIdParams struct {
	VariantId uuid.UUID
	Offset    int64
	Limit     int64
}

type CountStockMovementsByVariantIdParams struct {
	VariantId uuid.UUID
}
