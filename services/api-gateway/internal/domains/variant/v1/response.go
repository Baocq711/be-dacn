package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ListVariantsByProductIdResponse struct {
	Variants           []*VariantResponse      `json:"variants"`
	PaginationResponse *dto.PaginationResponse `json:"paginationResponse"`
}

type CreateVariantResponse struct {
	Variant *VariantResponse `json:"variant"`
}

type GetVariantByIdResponse struct {
	Variant *VariantResponse `json:"variant"`
}

type GetVariantBySkuResponse struct {
	Variant *VariantResponse `json:"variant"`
}

type UpdateVariantResponse struct {
	Variant *VariantResponse `json:"variant"`
}

type VariantResponse struct {
	VariantId         string            `json:"id"`
	ProductId         string            `json:"productId"`
	Sku               string            `json:"sku"`
	Name              string            `json:"name"`
	Price             int64             `json:"price"`
	Images            []string          `json:"images,omitempty"`
	Attributes        map[string]string `json:"attributes,omitempty"`
	CreatedAt         *time.Time        `json:"createdAt,omitempty"`
	UpdatedAt         *time.Time        `json:"updatedAt,omitempty"`
	Stock             int64             `json:"stock"`
	ReservedStock     int64             `json:"reservedStock"`
	LowStockThreshold int64             `json:"lowStockThreshold"`
	AllowPreOrder     bool              `json:"allowPreOrder"`
	IsLowStock        bool              `json:"isLowStock"`
}
