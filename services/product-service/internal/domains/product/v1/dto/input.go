package dto

import (
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type GetAllProductInput struct {
	*grpcDto.PaginationRequest
	OrderBy      *string
	CategoryId   *uuid.UUID
	CategorySlug *string
}

type CreateProductInput struct {
	Name        string
	Description *string
	BasePrice   int64
	Attributes  map[string]string
	CategoryId  *uuid.UUID
	Variants    []*CreateProductInput_Variant
	Images      []string
}

type GetProductByIdInput struct {
	ProductId uuid.UUID
}

type GetProductBySlugInput struct {
	Slug string
}

type UpdateProductInput struct {
	ProductId   uuid.UUID
	Name        *string
	Description *string
	BasePrice   *int64
	Attributes  map[string]string
	CategoryId  *uuid.UUID
	IsActive    *bool
	Variants    []*UpdateProductInput_Variant
	Images      []string
}

type DeleteProductInput struct {
	ProductId uuid.UUID
}

type GetProductsByIdsInput struct {
	ProductIds []uuid.UUID
}

type VirtualTryOnInput struct {
	PersonImageUrl     string
	ClothImageUrl      string
	GarmentDescription string
	IsChecked          *bool
	IsCheckedCrop      *bool
	DenoiseSteps       int64
	Seed               int64
}

type SearchProductsInput struct {
	*grpcDto.PaginationRequest
	OrderBy      *string
	CategoryId   *uuid.UUID
	CategorySlug *string
	MinPrice     *int64
	MaxPrice     *int64
	TagIds       []uuid.UUID
	MinRating    *float64
	InStockOnly  *bool
	OnSaleOnly   *bool
}

type AutocompleteProductsInput struct {
	Prefix string
	Limit  *int64
}

type CreateProductInput_Variant struct {
	Sku        string
	Name       string
	Price      int64
	Images     []string
	Attributes map[string]string
}

type UpdateProductInput_Variant struct {
	VariantId  *uuid.UUID
	Sku        string
	Name       string
	Price      int64
	Images     []string
	Attributes map[string]string
}
