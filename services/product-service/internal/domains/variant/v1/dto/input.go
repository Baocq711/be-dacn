package dto

import (
	dto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	uuid "github.com/google/uuid"
)

type CreateVariantInput struct {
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

type GetVariantByIdInput struct {
	VariantId uuid.UUID
}

type GetVariantBySkuInput struct {
	Sku string
}

type ListVariantsByProductIdInput struct {
	ProductId uuid.UUID
	*dto.PaginationRequest
	OrderBy *string
}

type UpdateVariantInput struct {
	VariantId         uuid.UUID
	Sku               *string
	Name              *string
	Price             *int64
	Images            []string
	Attributes        map[string]string
	LowStockThreshold *int64
	AllowPreOrder     *bool
}

type DeleteVariantInput struct {
	VariantId uuid.UUID
}

type GetVariantsByIdsInput struct {
	VariantIds []uuid.UUID
}
