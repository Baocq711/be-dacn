package dto

import grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type GetAllProductRequest struct {
	*grpcDto.PaginationRequest `field:"pagination"`
	OrderBy                    *string `field:"orderBy" validate:"omitempty,oneof=slug base_price createdAt" mod:"trim"`
	CategoryId                 *string `field:"categoryId" validate:"omitempty,uuidv7" mod:"trim"`
	CategorySlug               *string `field:"categorySlug" validate:"omitempty,slug" mod:"trim,slug"`
}

type CreateProductRequest struct {
	Name        string                          `field:"name" validate:"required,min=1" mod:"trim"`
	Description *string                         `field:"description" validate:"omitempty,min=1" mod:"trim"`
	BasePrice   int64                           `field:"basePrice" validate:"gte=0"`
	Attributes  map[string]string               `field:"attributes" validate:"omitempty" mod:"dive,keys,trim,endkeys,trim"`
	CategoryId  *string                         `field:"categoryId" validate:"omitempty,uuidv7" mod:"trim"`
	Variants    []*CreateProductRequest_Variant `field:"variants" validate:"omitempty,dive"`
	Images      []string                        `field:"images" validate:"omitempty,dive,url" mod:"dive,trim"`
}

type GetProductByIdRequest struct {
	ProductId string `field:"productId" validate:"required,uuidv7" mod:"trim"`
}

type GetProductBySlugRequest struct {
	Slug string `field:"slug" validate:"required,slug" mod:"trim,slug"`
}

type UpdateProductRequest struct {
	ProductId   string                          `field:"productId" validate:"required,uuidv7" mod:"trim"`
	Name        *string                         `field:"name" validate:"omitempty,min=1" mod:"trim"`
	Description *string                         `field:"description" validate:"omitempty,min=1" mod:"trim"`
	BasePrice   *int64                          `field:"basePrice" validate:"omitempty,gte=0"`
	Attributes  map[string]string               `field:"attributes" validate:"omitempty" mod:"dive,keys,trim,endkeys,trim"`
	CategoryId  *string                         `field:"categoryId" validate:"omitempty,uuidv7" mod:"trim"`
	IsActive    *bool                           `field:"isActive" validate:"omitempty"`
	Variants    []*UpdateProductRequest_Variant `field:"variants" validate:"omitempty,dive"`
	Images      []string                        `field:"images" validate:"omitempty,dive,url" mod:"dive,trim"`
}

type DeleteProductRequest struct {
	ProductId string `field:"productId" validate:"required,uuidv7" mod:"trim"`
}

type GetProductsByIdsRequest struct {
	ProductIds []string `field:"productIds" validate:"required,dive,uuidv7" mod:"dive,trim"`
}

type VirtualTryOnRequest struct {
	PersonImageUrl     string `field:"personImageUrl" validate:"required,url" mod:"trim"`
	ClothImageUrl      string `field:"clothImageUrl" validate:"required,url" mod:"trim"`
	GarmentDescription string `field:"garmentDescription" validate:"required,min=1,max=500" mod:"trim"`
	IsChecked          *bool  `field:"isChecked" validate:"omitempty"`
	IsCheckedCrop      *bool  `field:"isCheckedCrop" validate:"omitempty"`
	DenoiseSteps       int64  `field:"denoiseSteps" validate:"omitempty,gte=1,lte=40" mod:"default=40"`
	Seed               int64  `field:"seed" validate:"omitempty,gte=0"`
}

type SearchProductsRequest struct {
	*grpcDto.PaginationRequest `field:"pagination"`
	OrderBy                    *string  `field:"orderBy" validate:"omitempty,oneof=relevance price newest" mod:"trim"`
	CategoryId                 *string  `field:"categoryId" validate:"omitempty,uuidv7" mod:"trim"`
	CategorySlug               *string  `field:"categorySlug" validate:"omitempty,slug" mod:"trim,slug"`
	MinPrice                   *int64   `field:"minPrice" validate:"omitempty,gte=0"`
	MaxPrice                   *int64   `field:"maxPrice" validate:"omitempty,gte=0"`
	TagIds                     []string `field:"tagIds" validate:"omitempty,dive,uuidv7" mod:"dive,trim"`
	MinRating                  *float64 `field:"minRating" validate:"omitempty,gte=0,lte=5"`
	InStockOnly                *bool    `field:"inStockOnly" validate:"omitempty"`
	OnSaleOnly                 *bool    `field:"onSaleOnly" validate:"omitempty"`
}

type AutocompleteProductsRequest struct {
	Prefix string `field:"prefix" validate:"required,min=1,max=100" mod:"trim"`
	Limit  *int64 `field:"limit" validate:"omitempty,gte=1,lte=20"`
}

type CreateProductRequest_Variant struct {
	Sku        string            `field:"sku" validate:"required,min=1,max=255" mod:"trim"`
	Name       string            `field:"name" validate:"required,min=1,max=255" mod:"trim"`
	Price      int64             `field:"price" validate:"gte=0"`
	Images     []string          `field:"images" validate:"omitempty,dive,url" mod:"dive,trim"`
	Attributes map[string]string `field:"attributes" validate:"omitempty" mod:"dive,keys,trim,endkeys,trim"`
}

type UpdateProductRequest_Variant struct {
	VariantId  *string           `field:"variantId" validate:"omitempty,uuidv7" mod:"trim"`
	Sku        string            `field:"sku" validate:"required,min=1,max=255" mod:"trim"`
	Name       string            `field:"name" validate:"required,min=1,max=255" mod:"trim"`
	Price      int64             `field:"price" validate:"gte=0"`
	Images     []string          `field:"images" validate:"omitempty,dive,url" mod:"dive,trim"`
	Attributes map[string]string `field:"attributes" validate:"omitempty" mod:"dive,keys,trim,endkeys,trim"`
}
