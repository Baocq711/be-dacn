package dto

import (
	"time"

	uuid "github.com/google/uuid"
)

type CreateProductResult struct {
	ProductId   uuid.UUID
	CategoryId  *uuid.UUID
	Name        string
	Slug        string
	Description *string
	BasePrice   int64
	Attributes  map[string]string
	Images      []string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type GetAllProductsResult struct {
	ProductId uuid.UUID
	Name      string
	Slug      string
	BasePrice int64
	Images    []string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type GetProductByIdResult struct {
	ProductId   uuid.UUID
	CategoryId  *uuid.UUID
	Name        string
	Slug        string
	Description *string
	BasePrice   int64
	Attributes  map[string]string
	Images      []string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type GetProductBySlugResult struct {
	ProductId   uuid.UUID
	CategoryId  *uuid.UUID
	Name        string
	Slug        string
	Description *string
	BasePrice   int64
	Attributes  map[string]string
	Images      []string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type GetProductsByIdsResult struct {
	ProductId   uuid.UUID
	CategoryId  *uuid.UUID
	Name        string
	Slug        string
	Description *string
	BasePrice   int64
	Attributes  map[string]string
	Images      []string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type UpdateProductResult struct {
	ProductId   uuid.UUID
	CategoryId  *uuid.UUID
	Name        string
	Slug        string
	Description *string
	BasePrice   int64
	Attributes  map[string]string
	Images      []string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CreateVirtualTryOnResult struct {
	VirtualTryOnId     uuid.UUID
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
	CreatedAt          time.Time
}

type SearchProductsResult struct {
	ProductId uuid.UUID
	Name      string
	Slug      string
	BasePrice int64
	Images    []string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type AutocompleteProductsResult struct {
	ProductId uuid.UUID
	Name      string
	Slug      string
	BasePrice int64
	Images    []string
	SimScore  float32
}
