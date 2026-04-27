package dto

import (
	"github.com/google/uuid"
)

type CheckSkuExistsParams struct {
	Sku string
}

type CheckSkuExistsExcludeIdParams struct {
	Sku              string
	ExcludeVariantId uuid.UUID
}

type CountVariantsByProductIdParams struct {
	ProductId uuid.UUID
}

type CreateVariantParams struct {
	ProductId         uuid.UUID
	Sku               string
	Name              string
	Price             int64
	Images            []string
	Attributes        map[string]string
	Stock             int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type CreateVariantsWithBatchOneParams struct {
	ProductId  uuid.UUID
	Sku        string
	Name       string
	Price      int64
	Images     []string
	Attributes map[string]string
}

type DeleteVariantParams struct {
	VariantId uuid.UUID
}

type DeleteVariantsByProductIdParams struct {
	ProductId uuid.UUID
}

type GetVariantByIdParams struct {
	VariantId uuid.UUID
}

type GetVariantBySkuParams struct {
	Sku string
}

type GetVariantsByIdsParams struct {
	VariantIds []uuid.UUID
}

type ListVariantsByProductIdParams struct {
	ProductId uuid.UUID
	OrderBy   *string
	Order     *string
	Offset    int64
	Limit     int64
}

type UpdateVariantParams struct {
	Sku               *string
	Name              *string
	Price             *int64
	Images            []string
	Attributes        map[string]string
	LowStockThreshold *int64
	AllowPreOrder     *bool
	VariantId         uuid.UUID
}

type UpsertVariantsByProductIdBatchOneParams struct {
	ProductId  uuid.UUID
	Sku        string
	Name       string
	Price      int64
	Images     []string
	Attributes map[string]string
}

type SoftDeleteMissingVariantsParams struct {
	ProductId uuid.UUID
	KeepSkus  []string
}

type SoftDeleteMissingVariantsByIdsParams struct {
	ProductId      uuid.UUID
	KeepVariantIds []uuid.UUID
}

type ListVariantsByProductIdsParams struct {
	ProductIds []uuid.UUID
}
