package dto

import grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type CheckStockItemRequest struct {
	VariantId string `field:"variantId" validate:"required,uuidv7" mod:"trim"`
	Quantity  int64  `field:"quantity" validate:"gte=1"`
}

type CheckStockRequest struct {
	Items []*CheckStockItemRequest `field:"items" validate:"required,min=1,dive"`
}

type StockMutationItemRequest struct {
	VariantId string `field:"variantId" validate:"required,uuidv7" mod:"trim"`
	Quantity  int64  `field:"quantity" validate:"gte=1"`
}

type ReserveStockRequest struct {
	OrderId string                      `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	Items   []*StockMutationItemRequest `field:"items" validate:"required,min=1,dive"`
}

type ReleaseStockRequest struct {
	OrderId string                      `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	Items   []*StockMutationItemRequest `field:"items" validate:"required,min=1,dive"`
}

type DeductStockRequest struct {
	OrderId string                      `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	Items   []*StockMutationItemRequest `field:"items" validate:"required,min=1,dive"`
}

type ReturnStockRequest struct {
	OrderId string                      `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	Items   []*StockMutationItemRequest `field:"items" validate:"required,min=1,dive"`
	Note    *string                     `field:"note" validate:"omitempty" mod:"trim"`
}

type GetStockInfoRequest struct {
	VariantId string `field:"variantId" validate:"required,uuidv7" mod:"trim"`
}

type UpdateStockRequest struct {
	VariantId string  `field:"variantId" validate:"required,uuidv7" mod:"trim"`
	Stock     int64   `field:"stock" validate:"gte=0"`
	Note      *string `field:"note" validate:"omitempty" mod:"trim"`
}

type SetLowStockThresholdRequest struct {
	VariantId string `field:"variantId" validate:"required,uuidv7" mod:"trim"`
	Threshold int64  `field:"threshold" validate:"gte=0"`
}

type SetAllowPreOrderRequest struct {
	VariantId     string `field:"variantId" validate:"required,uuidv7" mod:"trim"`
	AllowPreOrder bool   `field:"allowPreOrder"`
}

type ListLowStockVariantsRequest struct {
	PaginationRequest *grpcDto.PaginationRequest `field:"paginationRequest"`
}

type GetStockMovementsRequest struct {
	VariantId         string                     `field:"variantId" validate:"required,uuidv7" mod:"trim"`
	PaginationRequest *grpcDto.PaginationRequest `field:"paginationRequest"`
}
