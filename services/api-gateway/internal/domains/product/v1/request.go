package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type ListProductsQuery struct {
	*dto.PaginationRequest
	OrderBy      *string `form:"orderBy" validate:"omitempty,oneof=slug basePrice createdAt updatedAt"`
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
	PersonImageUrl     string `json:"personImageUrl" validate:"required,url"`
	ClothImageUrl      string `json:"clothImageUrl" validate:"required,url"`
	GarmentDescription string `json:"garmentDescription" validate:"required,min=1,max=500"`
	IsChecked          *bool  `json:"isChecked" validate:"omitempty"`
	IsCheckedCrop      *bool  `json:"isCheckedCrop" validate:"omitempty"`
	DenoiseSteps       int64  `json:"denoiseSteps" validate:"omitempty,min=1,max=40"`
	Seed               int64  `json:"seed" validate:"omitempty,gte=0"`
}

type VirtualTryOnRequest struct {
	Body VirtualTryOnBody
}

type SearchProductsQuery struct {
	*dto.PaginationRequest
	OrderBy      *string  `form:"orderBy" validate:"omitempty,oneof=relevance price newest"`
	CategoryId   *string  `form:"categoryId" validate:"omitempty,uuidv7"`
	CategorySlug *string  `form:"categorySlug" validate:"omitempty,slug"`
	MinPrice     *int64   `form:"minPrice" validate:"omitempty,gte=0"`
	MaxPrice     *int64   `form:"maxPrice" validate:"omitempty,gte=0"`
	TagIds       []string `form:"tagIds" validate:"omitempty,dive,uuidv7"`
	MinRating    *float64 `form:"minRating" validate:"omitempty,gte=0,lte=5"`
	InStockOnly  *bool    `form:"inStockOnly" validate:"omitempty"`
	OnSaleOnly   *bool    `form:"onSaleOnly" validate:"omitempty"`
}

type SearchProductsRequest struct {
	Query SearchProductsQuery
}

type AutocompleteProductsQuery struct {
	Prefix string `form:"prefix" validate:"required,min=1,max=100"`
	Limit  *int64 `form:"limit" validate:"omitempty,gte=1,lte=20"`
}

type AutocompleteProductsRequest struct {
	Query AutocompleteProductsQuery
}
