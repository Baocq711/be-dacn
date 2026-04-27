package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ListVariantsByProductIdInput struct {
	ProductId string
	*dto.PaginationRequest
	OrderBy *string
}

type ListVariantsByProductIdResult struct {
	Variants           []*Variant
	PaginationResponse *dto.PaginationResponse
}

type CreateVariantInput struct {
	ProductId         string
	Sku               string
	Name              string
	Price             int64
	Images            []string
	Attributes        map[string]string
	Stock             int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type CreateVariantResult struct {
	Variant *Variant
}

type GetVariantByIdInput struct {
	VariantId string
}

type GetVariantByIdResult struct {
	Variant *Variant
}

type GetVariantBySkuInput struct {
	Sku string
}

type GetVariantBySkuResult struct {
	Variant *Variant
}

type UpdateVariantInput struct {
	VariantId         string
	Sku               *string
	Name              *string
	Price             *int64
	Images            []string
	Attributes        map[string]string
	LowStockThreshold *int64
	AllowPreOrder     *bool
}

type UpdateVariantResult struct {
	Variant *Variant
}

type DeleteVariantInput struct {
	VariantId string
}

type Variant struct {
	VariantId         string
	ProductId         string
	Sku               string
	Name              string
	Price             int64
	Images            []string
	Attributes        map[string]string
	CreatedAt         *time.Time
	UpdatedAt         *time.Time
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
	IsLowStock        bool
}
