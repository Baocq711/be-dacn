package dto

import grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type GetAllProductRequest struct {
	*grpcDto.PaginationRequest
	OrderBy      *string `validate:"omitempty,oneof=slug base_price created_at" mod:"trim"`
	CategoryId   *string `validate:"omitempty,uuidv7" mod:"trim"`
	CategorySlug *string `validate:"omitempty,slug" mod:"trim,slug"`
}

type CreateProductRequest struct {
	Name        string                          `validate:"required,min=1" mod:"trim"`
	Description *string                         `validate:"omitempty,min=1" mod:"trim"`
	BasePrice   int64                           `validate:"gte=0"`
	Attributes  map[string]string               `validate:"omitempty" mod:"dive,keys,trim,endkeys,trim"`
	CategoryId  *string                         `validate:"omitempty,uuidv7" mod:"trim"`
	Variants    []*CreateProductRequest_Variant `validate:"omitempty,dive"`
	Images      []string                        `validate:"omitempty,dive,url" mod:"dive,trim"`
}

type GetProductByIdRequest struct {
	ProductId string `validate:"required,uuidv7" mod:"trim"`
}

type GetProductBySlugRequest struct {
	Slug string `validate:"required,slug" mod:"trim,slug"`
}

type UpdateProductRequest struct {
	ProductId   string                          `validate:"required,uuidv7" mod:"trim"`
	Name        *string                         `validate:"omitempty,min=1" mod:"trim"`
	Description *string                         `validate:"omitempty,min=1" mod:"trim"`
	BasePrice   *int64                          `validate:"omitempty,gte=0"`
	Attributes  map[string]string               `validate:"omitempty" mod:"dive,keys,trim,endkeys,trim"`
	CategoryId  *string                         `validate:"omitempty,uuidv7" mod:"trim"`
	IsActive    *bool                           `validate:"omitempty"`
	Variants    []*UpdateProductRequest_Variant `validate:"omitempty,dive"`
	Images      []string                        `validate:"omitempty,dive,url" mod:"dive,trim"`
}

type DeleteProductRequest struct {
	ProductId string `validate:"required,uuidv7" mod:"trim"`
}

type GetProductsByIdsRequest struct {
	ProductIds []string `validate:"required,dive,uuidv7" mod:"dive,trim"`
}

type VirtualTryOnRequest struct {
	PersonImageUrl    string `validate:"required,url" mod:"trim"`
	ClothImageUrl     string `validate:"required,url" mod:"trim"`
	ClothType         string `validate:"omitempty,oneof=upper lower overall" mod:"trim"`
	NumInferenceSteps int64  `validate:"omitempty,gte=1,lte=100"`
}

type CreateProductRequest_Variant struct {
	Sku        string            `validate:"required,min=1,max=255" mod:"trim"`
	Name       string            `validate:"required,min=1,max=255" mod:"trim"`
	Price      int64             `validate:"gte=0"`
	Images     []string          `validate:"omitempty,dive,url" mod:"dive,trim"`
	Attributes map[string]string `validate:"omitempty" mod:"dive,keys,trim,endkeys,trim"`
}

type UpdateProductRequest_Variant struct {
	VariantId  *string           `validate:"omitempty,uuidv7" mod:"trim"`
	Sku        string            `validate:"required,min=1,max=255" mod:"trim"`
	Name       string            `validate:"required,min=1,max=255" mod:"trim"`
	Price      int64             `validate:"gte=0"`
	Images     []string          `validate:"omitempty,dive,url" mod:"dive,trim"`
	Attributes map[string]string `validate:"omitempty" mod:"dive,keys,trim,endkeys,trim"`
}
