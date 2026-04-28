package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type ListVariantsByProductIdUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type ListVariantsByProductIdQuery struct {
	*dto.PaginationRequest
	OrderBy *string `form:"orderBy" validate:"omitempty,oneof=created_at updated_at"`
}

type ListVariantsByProductIdRequest struct {
	Uri   ListVariantsByProductIdUri
	Query ListVariantsByProductIdQuery
}

type CreateVariantByProductIdUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type CreateVariantByProductIdBody struct {
	Sku               string            `json:"sku" validate:"required,min=1,max=255"`
	Name              string            `json:"name" validate:"required,min=1,max=255"`
	Price             int64             `json:"price" validate:"gte=0"`
	Images            []string          `json:"images" validate:"omitempty,dive,url"`
	Attributes        map[string]string `json:"attributes" validate:"omitempty"`
	Stock             int64             `json:"stock" validate:"gte=0"`
	LowStockThreshold int64             `json:"lowStockThreshold" validate:"gte=0"`
	AllowPreOrder     bool              `json:"allowPreOrder"`
}

type CreateVariantByProductIdRequest struct {
	Uri  CreateVariantByProductIdUri
	Body CreateVariantByProductIdBody
}

type CreateVariantBody struct {
	ProductId         string            `json:"productId" validate:"required,uuidv7"`
	Sku               string            `json:"sku" validate:"required,min=1,max=255"`
	Name              string            `json:"name" validate:"required,min=1,max=255"`
	Price             int64             `json:"price" validate:"gte=0"`
	Images            []string          `json:"images" validate:"omitempty,dive,url"`
	Attributes        map[string]string `json:"attributes" validate:"omitempty"`
	Stock             int64             `json:"stock" validate:"gte=0"`
	LowStockThreshold int64             `json:"lowStockThreshold" validate:"gte=0"`
	AllowPreOrder     bool              `json:"allowPreOrder"`
}

type CreateVariantRequest struct {
	Body CreateVariantBody
}

type GetVariantByIdUri struct {
	VariantId string `uri:"variantId" validate:"required,uuidv7"`
}

type GetVariantByIdRequest struct {
	Uri GetVariantByIdUri
}

type GetVariantBySkuUri struct {
	Sku string `uri:"sku" validate:"required,min=1,max=255"`
}

type GetVariantBySkuRequest struct {
	Uri GetVariantBySkuUri
}

type UpdateVariantUri struct {
	VariantId string `uri:"variantId" validate:"required,uuidv7"`
}

type UpdateVariantBody struct {
	Sku               *string           `json:"sku,omitempty" validate:"omitempty,min=1,max=255"`
	Name              *string           `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Price             *int64            `json:"price,omitempty" validate:"omitempty,gte=0"`
	Images            []string          `json:"images" validate:"omitempty,dive,url"`
	Attributes        map[string]string `json:"attributes" validate:"omitempty"`
	LowStockThreshold *int64            `json:"lowStockThreshold,omitempty" validate:"omitempty,gte=0"`
	AllowPreOrder     *bool             `json:"allowPreOrder,omitempty" validate:"omitempty"`
}

type UpdateVariantRequest struct {
	Uri  UpdateVariantUri
	Body UpdateVariantBody
}

type DeleteVariantUri struct {
	VariantId string `uri:"variantId" validate:"required,uuidv7"`
}

type DeleteVariantRequest struct {
	Uri DeleteVariantUri
}
