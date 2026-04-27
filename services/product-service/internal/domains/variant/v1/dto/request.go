package dto

import (
	dto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type CreateVariantRequest struct {
	ProductId         string            `validate:"required,uuidv7" mod:"trim"`
	Sku               string            `validate:"required,min=1,max=100" mod:"trim"`
	Name              string            `validate:"required,min=1,max=255" mod:"trim"`
	Price             int64             `validate:"gte=0"`
	Images            []string          `validate:"dive,url" mod:"default=[],dive,trim"`
	Attributes        map[string]string `validate:"dive,keys,min=1,max=255,endkeys,min=1,max=255" mod:"default={},dive,keys,trim,endkeys,trim"`
	Stock             int64             `validate:"gte=0"`
	LowStockThreshold int64             `validate:"gte=0"`
	AllowPreOrder     bool
}

type GetVariantByIdRequest struct {
	VariantId string `validate:"required,uuidv7" mod:"trim"`
}

type GetVariantBySkuRequest struct {
	Sku string `validate:"required,min=1,max=100" mod:"trim"`
}

type ListVariantsByProductIdRequest struct {
	ProductId              string `validate:"required,uuidv7" mod:"trim"`
	*dto.PaginationRequest `validate:"required" mod:"embed"`
	OrderBy                *string `validate:"omitempty,oneof=created_at updated_at" mod:"trim"`
}

type UpdateVariantRequest struct {
	VariantId         string            `validate:"required,uuidv7" mod:"trim"`
	Sku               *string           `validate:"omitempty,min=1,max=100" mod:"trim"`
	Name              *string           `validate:"omitempty,min=1,max=255" mod:"trim"`
	Price             *int64            `validate:"omitempty,gte=0"`
	Images            []string          `validate:"omitempty,dive,url" mod:"dive,trim"`
	Attributes        map[string]string `validate:"omitempty,dive,keys,min=1,max=255,endkeys,min=1,max=255" mod:"dive,keys,trim,endkeys,trim"`
	LowStockThreshold *int64            `validate:"omitempty,gte=0"`
	AllowPreOrder     *bool
}

type DeleteVariantRequest struct {
	VariantId string `validate:"required,uuidv7" mod:"trim"`
}

type GetVariantsByIdsRequest struct {
	VariantIds []string `validate:"required,min=1,unique,dive,uuidv7" mod:"dive,trim"`
}
