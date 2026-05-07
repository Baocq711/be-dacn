package v1

import "github.com/google/uuid"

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
