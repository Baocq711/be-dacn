package dto

import (
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type CheckStockItemInput struct {
	VariantId uuid.UUID
	Quantity  int64
}

type CheckStockInput struct {
	Items []*CheckStockItemInput
}

type StockMutationItemInput struct {
	VariantId uuid.UUID
	Quantity  int64
}

type ReserveStockInput struct {
	OrderId uuid.UUID
	Items   []*StockMutationItemInput
}

type ReleaseStockInput struct {
	OrderId uuid.UUID
	Items   []*StockMutationItemInput
}

type DeductStockInput struct {
	OrderId uuid.UUID
	Items   []*StockMutationItemInput
}

type ReturnStockInput struct {
	OrderId uuid.UUID
	Items   []*StockMutationItemInput
	Note    *string
}

type GetStockInfoInput struct {
	VariantId uuid.UUID
}

type UpdateStockInput struct {
	VariantId uuid.UUID
	Stock     int64
	Note      *string
}

type SetLowStockThresholdInput struct {
	VariantId uuid.UUID
	Threshold int64
}

type SetAllowPreOrderInput struct {
	VariantId     uuid.UUID
	AllowPreOrder bool
}

type ListLowStockVariantsInput struct {
	PaginationRequest *grpcDto.PaginationRequest
}

type GetStockMovementsInput struct {
	VariantId         uuid.UUID
	PaginationRequest *grpcDto.PaginationRequest
}
