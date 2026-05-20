package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ListProductsResponse struct {
	Products           []*ProductResponse      `json:"products"`
	PaginationResponse *dto.PaginationResponse `json:"pagination"`
}

type CreateProductResponse struct {
	Product  *ProductResponse          `json:"product"`
	Variants []*ProductVariantResponse `json:"variants,omitempty"`
}

type GetProductByIdResponse struct {
	Product  *ProductResponse          `json:"product"`
	Variants []*ProductVariantResponse `json:"variants,omitempty"`
	Category *CategoryResponse         `json:"category,omitempty"`
	Tags     []*TagResponse            `json:"tags,omitempty"`
}

type GetProductBySlugResponse struct {
	Product  *ProductResponse          `json:"product"`
	Variants []*ProductVariantResponse `json:"variants,omitempty"`
	Category *CategoryResponse         `json:"category,omitempty"`
	Tags     []*TagResponse            `json:"tags,omitempty"`
}

type UpdateProductResponse struct {
	Product  *ProductResponse          `json:"product"`
	Variants []*ProductVariantResponse `json:"variants,omitempty"`
	Category *CategoryResponse         `json:"category,omitempty"`
	Tags     []*TagResponse            `json:"tags,omitempty"`
}

type ProductResponse struct {
	ProductId   string            `json:"productId"`
	Name        string            `json:"name"`
	Slug        string            `json:"slug"`
	Description *string           `json:"description,omitempty"`
	BasePrice   int64             `json:"basePrice"`
	Attributes  map[string]string `json:"attributes,omitempty"`
	IsActive    bool              `json:"isActive"`
	CreatedAt   *time.Time        `json:"createdAt,omitempty"`
	UpdatedAt   *time.Time        `json:"updatedAt,omitempty"`
	CategoryId  *string           `json:"categoryId,omitempty"`
	Images      []string          `json:"images,omitempty"`
}

type ProductVariantResponse struct {
	VariantId         string            `json:"variantId"`
	ProductId         string            `json:"productId"`
	Sku               string            `json:"sku"`
	Name              string            `json:"name"`
	Price             int64             `json:"price"`
	Images            []string          `json:"images,omitempty"`
	Attributes        map[string]string `json:"attributes,omitempty"`
	CreatedAt         *time.Time        `json:"createdAt,omitempty"`
	UpdatedAt         *time.Time        `json:"updatedAt,omitempty"`
	Stock             int64             `json:"stock"`
	ReservedStock     int64             `json:"reservedStock"`
	LowStockThreshold int64             `json:"lowStockThreshold"`
	AllowPreOrder     bool              `json:"allowPreOrder"`
}

type CategoryResponse struct {
	CategoryId string     `json:"categoryId"`
	Name       string     `json:"name"`
	Slug       string     `json:"slug"`
	Path       string     `json:"path"`
	Level      int64      `json:"level"`
	IsActive   bool       `json:"isActive"`
	CreatedAt  *time.Time `json:"createdAt,omitempty"`
	UpdatedAt  *time.Time `json:"updatedAt,omitempty"`
}

type VirtualTryOnResponse struct {
	VirtualTryOnId string    `json:"virtualTryOnId"`
	PersonImageUrl string    `json:"personImageUrl"`
	ClothImageUrl  string    `json:"clothImageUrl"`
	ResultImageUrl string    `json:"resultImageUrl"`
	MaskImageUrl   string    `json:"maskImageUrl"`
	ProcessingTime float64   `json:"processingTime"`
	CreatedAt      time.Time `json:"createdAt"`
}

type TagResponse struct {
	TagId       string     `json:"tagId"`
	Name        string     `json:"name"`
	Slug        string     `json:"slug"`
	Description *string    `json:"description,omitempty"`
	Icon        *string    `json:"icon,omitempty"`
	Color       *string    `json:"color,omitempty"`
	IsActive    bool       `json:"isActive"`
	CreatedAt   *time.Time `json:"createdAt,omitempty"`
	UpdatedAt   *time.Time `json:"updatedAt,omitempty"`
}

type SearchProductsResponse struct {
	Products           []*ProductResponse      `json:"products"`
	PaginationResponse *dto.PaginationResponse `json:"pagination"`
}

type AutocompleteSuggestionResponse struct {
	ProductId string   `json:"productId"`
	Name      string   `json:"name"`
	Slug      string   `json:"slug"`
	BasePrice int64    `json:"basePrice"`
	Images    []string `json:"images,omitempty"`
}

type AutocompleteProductsResponse struct {
	Suggestions []*AutocompleteSuggestionResponse `json:"suggestions"`
}
