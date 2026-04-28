package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type CheckStockItemBody struct {
	VariantId string `json:"variantId" validate:"required,uuidv7"`
	Quantity  int64  `json:"quantity" validate:"required,min=1"`
}

type CheckStockBody struct {
	Items []*CheckStockItemBody `json:"items" validate:"required,min=1,dive"`
}

type CheckStockRequest struct {
	Body CheckStockBody
}

type GetStockInfoUri struct {
	VariantId string `uri:"variantId" validate:"required,uuidv7"`
}

type GetStockInfoRequest struct {
	Uri GetStockInfoUri
}

type UpdateStockUri struct {
	VariantId string `uri:"variantId" validate:"required,uuidv7"`
}

type UpdateStockBody struct {
	Stock int64   `json:"stock" validate:"gte=0"`
	Note  *string `json:"note,omitempty" validate:"omitempty,max=1000"`
}

type UpdateStockRequest struct {
	Uri  UpdateStockUri
	Body UpdateStockBody
}

type SetLowStockThresholdUri struct {
	VariantId string `uri:"variantId" validate:"required,uuidv7"`
}

type SetLowStockThresholdBody struct {
	Threshold int64 `json:"threshold" validate:"gte=0"`
}

type SetLowStockThresholdRequest struct {
	Uri  SetLowStockThresholdUri
	Body SetLowStockThresholdBody
}

type SetAllowPreOrderUri struct {
	VariantId string `uri:"variantId" validate:"required,uuidv7"`
}

type SetAllowPreOrderBody struct {
	AllowPreOrder bool `json:"allowPreOrder"`
}

type SetAllowPreOrderRequest struct {
	Uri  SetAllowPreOrderUri
	Body SetAllowPreOrderBody
}

type ListLowStockVariantsQuery struct {
	*dto.PaginationRequest
}

type ListLowStockVariantsRequest struct {
	Query ListLowStockVariantsQuery
}

type GetStockMovementsUri struct {
	VariantId string `uri:"variantId" validate:"required,uuidv7"`
}

type GetStockMovementsQuery struct {
	*dto.PaginationRequest
}

type GetStockMovementsRequest struct {
	Uri   GetStockMovementsUri
	Query GetStockMovementsQuery
}

type StockMutationItemBody struct {
	VariantId string `json:"variantId" validate:"required,uuidv7"`
	Quantity  int64  `json:"quantity" validate:"required,min=1"`
}

type ReserveStockBody struct {
	OrderId string                   `json:"orderId" validate:"required,uuidv7"`
	Items   []*StockMutationItemBody `json:"items" validate:"required,min=1,dive"`
}

type ReserveStockRequest struct {
	Body ReserveStockBody
}

type ReleaseStockBody struct {
	OrderId string                   `json:"orderId" validate:"required,uuidv7"`
	Items   []*StockMutationItemBody `json:"items" validate:"required,min=1,dive"`
}

type ReleaseStockRequest struct {
	Body ReleaseStockBody
}

type DeductStockBody struct {
	OrderId string                   `json:"orderId" validate:"required,uuidv7"`
	Items   []*StockMutationItemBody `json:"items" validate:"required,min=1,dive"`
}

type DeductStockRequest struct {
	Body DeductStockBody
}

type ReturnStockBody struct {
	OrderId string                   `json:"orderId" validate:"required,uuidv7"`
	Items   []*StockMutationItemBody `json:"items" validate:"required,min=1,dive"`
	Note    *string                  `json:"note,omitempty" validate:"omitempty,max=1000"`
}

type ReturnStockRequest struct {
	Body ReturnStockBody
}
