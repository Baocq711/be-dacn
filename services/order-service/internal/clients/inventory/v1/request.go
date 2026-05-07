package v1

import "github.com/google/uuid"

type StockMutationItem struct {
	VariantId uuid.UUID
	Quantity  int64
}

type CheckStockRequest struct {
	Items []*StockMutationItem
}

type ReserveStockRequest struct {
	OrderId uuid.UUID
	Items   []*StockMutationItem
}

type ReleaseStockRequest struct {
	OrderId uuid.UUID
	Items   []*StockMutationItem
}

type DeductStockRequest struct {
	OrderId uuid.UUID
	Items   []*StockMutationItem
}

type ReturnStockRequest struct {
	OrderId uuid.UUID
	Items   []*StockMutationItem
	Note    *string
}
