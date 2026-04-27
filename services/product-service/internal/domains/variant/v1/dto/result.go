package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateVariantResult struct {
	VariantId         uuid.UUID
	ProductId         uuid.UUID
	Sku               string
	Name              string
	Price             int64
	Images            []string
	Attributes        map[string]string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type CreateVariantsWithBatchOneResult struct {
	VariantId         uuid.UUID
	ProductId         uuid.UUID
	Sku               string
	Name              string
	Price             int64
	Images            []string
	Attributes        map[string]string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type GetVariantByIdResult struct {
	VariantId         uuid.UUID
	ProductId         uuid.UUID
	Sku               string
	Name              string
	Price             int64
	Images            []string
	Attributes        map[string]string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type GetVariantBySkuResult struct {
	VariantId         uuid.UUID
	ProductId         uuid.UUID
	Sku               string
	Name              string
	Price             int64
	Images            []string
	Attributes        map[string]string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type GetVariantsByIdsResult struct {
	VariantId         uuid.UUID
	ProductId         uuid.UUID
	Sku               string
	Name              string
	Price             int64
	Images            []string
	Attributes        map[string]string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type ListVariantsByProductIdResult struct {
	VariantId         uuid.UUID
	ProductId         uuid.UUID
	Sku               string
	Name              string
	Price             int64
	Images            []string
	Attributes        map[string]string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type UpdateVariantResult struct {
	VariantId         uuid.UUID
	ProductId         uuid.UUID
	Sku               string
	Name              string
	Price             int64
	Images            []string
	Attributes        map[string]string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type UpsertVariantsByProductIdBatchOneResult struct {
	VariantId         uuid.UUID
	ProductId         uuid.UUID
	Sku               string
	Name              string
	Price             int64
	Images            []string
	Attributes        map[string]string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type ListVariantsByProductIdsResult struct {
	VariantId         uuid.UUID
	ProductId         uuid.UUID
	Sku               string
	Name              string
	Price             int64
	Images            []string
	Attributes        map[string]string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}
