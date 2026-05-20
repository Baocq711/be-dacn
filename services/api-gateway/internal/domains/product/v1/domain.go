package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ListProductsInput struct {
	*dto.PaginationRequest
	OrderBy      *string
	CategoryId   *string
	CategorySlug *string
}

type ListProductsResult struct {
	Products           []*Product
	PaginationResponse *dto.PaginationResponse
}

type CreateProductInput struct {
	Name        string
	Description *string
	BasePrice   int64
	Attributes  map[string]string
	CategoryId  *string
	Variants    []*ProductVariantInput
	Images      []string
}

type CreateProductResult struct {
	Product  *Product
	Variants []*ProductVariant
}

type GetProductByIdInput struct {
	ProductId string
}

type GetProductByIdResult struct {
	Product  *Product
	Variants []*ProductVariant
	Category *Category
	Tags     []*Tag
}

type GetProductBySlugInput struct {
	Slug string
}

type GetProductBySlugResult struct {
	Product  *Product
	Variants []*ProductVariant
	Category *Category
	Tags     []*Tag
}

type UpdateProductInput struct {
	ProductId   string
	Name        *string
	Description *string
	BasePrice   *int64
	Attributes  map[string]string
	CategoryId  *string
	IsActive    *bool
	Variants    []*ProductVariantInput
	Images      []string
}

type UpdateProductResult struct {
	Product  *Product
	Variants []*ProductVariant
	Category *Category
	Tags     []*Tag
}

type DeleteProductInput struct {
	ProductId string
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

type VirtualTryOnResult struct {
	VirtualTryOnId string
	PersonImageUrl string
	ClothImageUrl  string
	ResultImageUrl string
	MaskImageUrl   string
	ProcessingTime float64
	CreatedAt      time.Time
}

type Product struct {
	ProductId   string
	Name        string
	Slug        string
	Description *string
	BasePrice   int64
	Attributes  map[string]string
	IsActive    bool
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
	CategoryId  *string
	Images      []string
}

type ProductVariantInput struct {
	VariantId  *string
	Sku        string
	Name       string
	Price      int64
	Images     []string
	Attributes map[string]string
}

type ProductVariant struct {
	VariantId         string
	ProductId         string
	Sku               string
	Name              string
	Price             int64
	Images            []string
	Attributes        map[string]string
	CreatedAt         *time.Time
	UpdatedAt         *time.Time
	Stock             int64
	ReservedStock     int64
	LowStockThreshold int64
	AllowPreOrder     bool
}

type Category struct {
	CategoryId string
	Name       string
	Slug       string
	Path       string
	Level      int64
	IsActive   bool
	CreatedAt  *time.Time
	UpdatedAt  *time.Time
}

type Tag struct {
	TagId       string
	Name        string
	Slug        string
	Description *string
	Icon        *string
	Color       *string
	IsActive    bool
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
}

type SearchProductsInput struct {
	*dto.PaginationRequest
	OrderBy      *string
	CategoryId   *string
	CategorySlug *string
	MinPrice     *int64
	MaxPrice     *int64
	TagIds       []string
	MinRating    *float64
	InStockOnly  *bool
	OnSaleOnly   *bool
}

type SearchProductsResult struct {
	Products           []*Product
	PaginationResponse *dto.PaginationResponse
}

type AutocompleteProductsInput struct {
	Prefix string
	Limit  *int64
}

type AutocompleteProductsResult struct {
	Suggestions []*AutocompleteSuggestion
}

type AutocompleteSuggestion struct {
	ProductId string
	Name      string
	Slug      string
	BasePrice int64
	Images    []string
}
