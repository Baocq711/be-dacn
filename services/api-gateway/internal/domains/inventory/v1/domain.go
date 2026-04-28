package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type CheckStockInput struct {
	Items []*CheckStockItemInput
}

type CheckStockItemInput struct {
	VariantId string
	Quantity  int64
}

type CheckStockResult struct {
	AllAvailable bool
	Items        []*CheckStockResultItem
}

type CheckStockResultItem struct {
	VariantId     string
	Available     bool
	Stock         int64
	ReservedStock int64
	AllowPreOrder bool
}

type GetStockInfoInput struct {
	VariantId string
}

type GetStockInfoResult struct {
	StockInfo *StockInfo
}

type UpdateStockInput struct {
	VariantId string
	Stock     int64
	Note      *string
}

type UpdateStockResult struct {
	StockInfo *StockInfo
}

type SetLowStockThresholdInput struct {
	VariantId string
	Threshold int64
}

type SetLowStockThresholdResult struct {
	StockInfo *StockInfo
}

type SetAllowPreOrderInput struct {
	VariantId     string
	AllowPreOrder bool
}

type SetAllowPreOrderResult struct {
	StockInfo *StockInfo
}

type ListLowStockVariantsInput struct {
	*dto.PaginationRequest
}

type ListLowStockVariantsResult struct {
	Items              []*StockInfo
	PaginationResponse *dto.PaginationResponse
}

type GetStockMovementsInput struct {
	VariantId string
	*dto.PaginationRequest
}

type GetStockMovementsResult struct {
	Movements          []*StockMovement
	PaginationResponse *dto.PaginationResponse
}

type ReserveStockInput struct {
	OrderId string
	Items   []*StockMutationItemInput
}

type ReleaseStockInput struct {
	OrderId string
	Items   []*StockMutationItemInput
}

type DeductStockInput struct {
	OrderId string
	Items   []*StockMutationItemInput
}

type ReturnStockInput struct {
	OrderId string
	Items   []*StockMutationItemInput
	Note    *string
}

type StockMutationItemInput struct {
	VariantId string
	Quantity  int64
}

type StockInfo struct {
	VariantId         string
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
	IsLowStock        bool
}

type StockMovement struct {
	MovementId          string
	VariantId           string
	Type                string
	Delta               int64
	StockBefore         int64
	StockAfter          int64
	ReservedStockBefore int64
	ReservedStockAfter  int64
	OrderId             *string
	Note                *string
	CreatedAt           *time.Time
}
