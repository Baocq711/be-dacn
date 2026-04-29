package dto

import grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type CreateVariantRequest struct {
	ProductId         string            `field:"productId" validate:"required,uuidv7" mod:"trim"`
	Sku               string            `field:"sku" validate:"required,min=1,max=100" mod:"trim"`
	Name              string            `field:"name" validate:"required,min=1,max=255" mod:"trim"`
	Price             int64             `field:"price" validate:"gte=0"`
	Images            []string          `field:"images" validate:"omitempty,dive,url" mod:"default=[],dive,trim"`
	Attributes        map[string]string `field:"attributes" validate:"omitempty" mod:"default={},dive,keys,trim,endkeys,trim"`
	Stock             int64             `field:"stock" validate:"gte=0"`
	LowStockThreshold int64             `field:"lowStockThreshold" validate:"gte=0"`
	AllowPreOrder     bool              `field:"allowPreOrder" validate:"omitempty"`
}

type GetVariantByIdRequest struct {
	VariantId string `field:"variantId" validate:"required,uuidv7" mod:"trim"`
}

type GetVariantBySkuRequest struct {
	Sku string `field:"sku" validate:"required,min=1,max=100" mod:"trim"`
}

type ListVariantsByProductIdRequest struct {
	ProductId                  string `field:"productId" validate:"required,uuidv7" mod:"trim"`
	*grpcDto.PaginationRequest `field:"paginationRequest"`
	OrderBy                    *string `field:"orderBy" validate:"omitempty,oneof=created_at updated_at name price sku" mod:"trim"`
}

type UpdateVariantRequest struct {
	VariantId         string            `field:"variantId" validate:"required,uuidv7" mod:"trim"`
	Sku               *string           `field:"sku" validate:"omitempty,min=1,max=100" mod:"trim"`
	Name              *string           `field:"name" validate:"omitempty,min=1,max=255" mod:"trim"`
	Price             *int64            `field:"price" validate:"omitempty,gte=0"`
	Images            []string          `field:"images" validate:"omitempty,dive,url" mod:"dive,trim"`
	Attributes        map[string]string `field:"attributes" validate:"omitempty" mod:"dive,keys,trim,endkeys,trim"`
	LowStockThreshold *int64            `field:"lowStockThreshold" validate:"omitempty,gte=0"`
	AllowPreOrder     *bool             `field:"allowPreOrder" validate:"omitempty"`
}

type DeleteVariantRequest struct {
	VariantId string `field:"variantId" validate:"required,uuidv7" mod:"trim"`
}

type GetVariantsByIdsRequest struct {
	VariantIds []string `field:"variantIds" validate:"required,min=1,dive,uuidv7" mod:"dive,trim"`
}
