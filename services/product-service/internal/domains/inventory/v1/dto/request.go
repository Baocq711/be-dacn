package dto

import (
	dto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type CheckStockItemRequest struct {
	VariantId string `validate:"required,uuidv7" mod:"trim"`
	Quantity  int64  `validate:"gte=1"`
}

type CheckStockRequest struct {
	Items []*CheckStockItemRequest `validate:"required,min=1,dive"`
}

type StockMutationItemRequest struct {
	VariantId string `validate:"required,uuidv7" mod:"trim"`
	Quantity  int64  `validate:"gte=1"`
}

type ReserveStockRequest struct {
	OrderId string                      `validate:"required,uuidv7" mod:"trim"`
	Items   []*StockMutationItemRequest `validate:"required,min=1,dive"`
}

type ReleaseStockRequest struct {
	OrderId string                      `validate:"required,uuidv7" mod:"trim"`
	Items   []*StockMutationItemRequest `validate:"required,min=1,dive"`
}

type DeductStockRequest struct {
	OrderId string                      `validate:"required,uuidv7" mod:"trim"`
	Items   []*StockMutationItemRequest `validate:"required,min=1,dive"`
}

type ReturnStockRequest struct {
	OrderId string                      `validate:"required,uuidv7" mod:"trim"`
	Items   []*StockMutationItemRequest `validate:"required,min=1,dive"`
	Note    *string                     `validate:"omitempty" mod:"trim"`
}

type GetStockInfoRequest struct {
	VariantId string `validate:"required,uuidv7" mod:"trim"`
}

type UpdateStockRequest struct {
	VariantId string  `validate:"required,uuidv7" mod:"trim"`
	Stock     int64   `validate:"gte=0"`
	Note      *string `validate:"omitempty" mod:"trim"`
}

type SetLowStockThresholdRequest struct {
	VariantId string `validate:"required,uuidv7" mod:"trim"`
	Threshold int64  `validate:"gte=0"`
}

type SetAllowPreOrderRequest struct {
	VariantId     string `validate:"required,uuidv7" mod:"trim"`
	AllowPreOrder bool
}

type ListLowStockVariantsRequest struct {
	*dto.PaginationRequest `validate:"required" mod:"embed"`
}

type GetStockMovementsRequest struct {
	VariantId              string `validate:"required,uuidv7" mod:"trim"`
	*dto.PaginationRequest `validate:"required" mod:"embed"`
}
