package dto

import (
	"github.com/google/uuid"
)

type CheckProductExistsParams struct {
	ProductId uuid.UUID
}

type CheckProductSlugExistsParams struct {
	Slug string
}

type CountProductsParams struct {
	Search       *string
	CategoryId   *uuid.UUID
	CategoryPath *string
}

type CreateProductParams struct {
	ProductId   *uuid.UUID
	CategoryId  *uuid.UUID
	Name        string
	Slug        string
	Description *string
	BasePrice   int64
	Attributes  map[string]string
	Images      []string
}

type DeleteProductParams struct {
	ProductId uuid.UUID
}

type GetAllProductsParams struct {
	Search       *string
	CategoryId   *uuid.UUID
	CategoryPath *string
	OrderBy      *string
	Order        *string
	Offset       int64
	Limit        int64
}

type GetProductByIdParams struct {
	ProductId uuid.UUID
}

type GetProductBySlugParams struct {
	Slug string
}

type GetProductsByIdsParams struct {
	ProductIds []uuid.UUID
}

type UpdateProductParams struct {
	Name        *string
	Description *string
	BasePrice   *int64
	Attributes  map[string]string
	Images      []string
	CategoryId  *uuid.UUID
	IsActive    *bool
	ProductId   uuid.UUID
}

type CreateVirtualTryOnParams struct {
	UserId             uuid.UUID
	PersonImageUrl     string
	ClothImageUrl      string
	ResultImageUrl     string
	MaskImageUrl       string
	GarmentDescription string
	IsChecked          bool
	IsCheckedCrop      bool
	DenoiseSteps       int64
	Seed               int64
	ProcessingTime     float64
}

type SearchProductsParams struct {
	Search       *string
	CategoryId   *uuid.UUID
	CategoryPath *string
	MinPrice     *int64
	MaxPrice     *int64
	TagIds       []uuid.UUID
	InStockOnly  *bool
	OnSaleOnly   *bool
	MinRating    *float64
	OrderBy      *string
	Order        *string
	Offset       int64
	Limit        int64
}

type CountSearchProductsParams struct {
	Search       *string
	CategoryId   *uuid.UUID
	CategoryPath *string
	MinPrice     *int64
	MaxPrice     *int64
	TagIds       []uuid.UUID
	InStockOnly  *bool
	OnSaleOnly   *bool
	MinRating    *float64
}

type AutocompleteProductsParams struct {
	Prefix string
	Limit  int64
}
