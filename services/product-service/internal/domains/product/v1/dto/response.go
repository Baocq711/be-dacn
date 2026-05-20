package dto

import (
	"time"

	categoryDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/category/v1/dto"
	tagDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/tag/v1/dto"
	variantDtoV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/variant/v1/dto"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type GetAllProductResponse struct {
	Products           []*Product
	PaginationResponse *grpcDto.PaginationResponse
}

type CreateProductResponse struct {
	Product  *Product
	Variants []*variantDtoV1.Variant
}

type GetProductByIdResponse struct {
	Product  *Product
	Variants []*variantDtoV1.Variant
	Category *categoryDtoV1.Category
	Tags     []*tagDtoV1.Tag
}

type GetProductBySlugResponse struct {
	Product  *Product
	Variants []*variantDtoV1.Variant
	Category *categoryDtoV1.Category
	Tags     []*tagDtoV1.Tag
}

type UpdateProductResponse struct {
	Product  *Product
	Variants []*variantDtoV1.Variant
	Category *categoryDtoV1.Category
	Tags     []*tagDtoV1.Tag
}

type GetProductsByIdsResponse struct {
	Products []*GetProductsByIdsResponse_ProductWithVariants
}

type VirtualTryOnResponse struct {
	VirtualTryOnId uuid.UUID
	PersonImageUrl string
	ClothImageUrl  string
	ResultImageUrl string
	MaskImageUrl   string
	ProcessingTime float64
	CreatedAt      time.Time
}

type Product struct {
	ProductId   uuid.UUID
	Name        string
	Slug        string
	Description *string
	BasePrice   int64
	Attributes  map[string]string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CategoryId  *uuid.UUID
	Images      []string
}

type GetProductsByIdsResponse_ProductWithVariants struct {
	Product  *Product
	Variants []*variantDtoV1.Variant
}

type SearchProductsResponse struct {
	Products           []*Product
	PaginationResponse *grpcDto.PaginationResponse
}

type AutocompleteProductsResponse struct {
	Suggestions []*AutocompleteProductsResponse_Suggestion
}

type AutocompleteProductsResponse_Suggestion struct {
	ProductId uuid.UUID
	Name      string
	Slug      string
	BasePrice int64
	Images    []string
}
