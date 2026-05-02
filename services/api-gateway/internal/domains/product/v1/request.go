package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type ListProductsQuery struct {
	*dto.PaginationRequest
	OrderBy      *string `form:"orderBy" validate:"omitempty,oneof=slug base_price created_at updated_at"`
	CategoryId   *string `form:"categoryId" validate:"omitempty,uuidv7"`
	CategorySlug *string `form:"categorySlug" validate:"omitempty,slug"`
}

type ListProductsRequest struct {
	Query ListProductsQuery
}

type ProductVariantBody struct {
	VariantId  *string           `json:"variantId,omitempty" validate:"omitempty,uuidv7"`
	Sku        string            `json:"sku" validate:"required,min=1,max=255"`
	Name       string            `json:"name" validate:"required,min=1,max=255"`
	Price      int64             `json:"price" validate:"gte=0"`
	Images     []string          `json:"images" validate:"omitempty,dive,url"`
	Attributes map[string]string `json:"attributes" validate:"omitempty"`
}

type CreateProductBody struct {
	Name        string                `json:"name" validate:"required,min=1,max=255"`
	Description *string               `json:"description,omitempty" validate:"omitempty,min=1"`
	BasePrice   int64                 `json:"basePrice" validate:"gte=0"`
	Attributes  map[string]string     `json:"attributes" validate:"omitempty"`
	CategoryId  *string               `json:"categoryId,omitempty" validate:"omitempty,uuidv7"`
	Variants    []*ProductVariantBody `json:"variants" validate:"omitempty,dive"`
	Images      []string              `json:"images" validate:"omitempty,dive,url"`
}

type CreateProductRequest struct {
	Body CreateProductBody
}

type GetProductByIdUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type GetProductByIdRequest struct {
	Uri GetProductByIdUri
}

type GetProductBySlugUri struct {
	Slug string `uri:"slug" validate:"required,slug"`
}

type GetProductBySlugRequest struct {
	Uri GetProductBySlugUri
}

type UpdateProductUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type UpdateProductBody struct {
	Name        *string               `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Description *string               `json:"description,omitempty" validate:"omitempty,min=1"`
	BasePrice   *int64                `json:"basePrice,omitempty" validate:"omitempty,gte=0"`
	Attributes  map[string]string     `json:"attributes" validate:"omitempty"`
	CategoryId  *string               `json:"categoryId,omitempty" validate:"omitempty,uuidv7"`
	IsActive    *bool                 `json:"isActive,omitempty" validate:"omitempty"`
	Variants    []*ProductVariantBody `json:"variants" validate:"omitempty,dive"`
	Images      []string              `json:"images" validate:"omitempty,dive,url"`
}

type UpdateProductRequest struct {
	Uri  UpdateProductUri
	Body UpdateProductBody
}

type DeleteProductUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type DeleteProductRequest struct {
	Uri DeleteProductUri
}

type VirtualTryOnBody struct {
	PersonImageUrl    string `json:"personImageUrl" validate:"required,url"`
	ClothImageUrl     string `json:"clothImageUrl" validate:"required,url"`
	ClothType         string `json:"clothType" validate:"omitempty,oneof=upper overall"`
	NumInferenceSteps int64  `json:"numInferenceSteps" validate:"omitempty,min=10,max=100"`
}

type VirtualTryOnRequest struct {
	Body VirtualTryOnBody
}
