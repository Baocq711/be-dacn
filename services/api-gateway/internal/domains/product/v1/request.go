package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type ListProductsQuery struct {
	*dto.PaginationRequest
	OrderBy      *string `form:"orderBy" validate:"omitempty,oneof=slug base_price created_at updated_at"`
	CategoryId   *string `form:"categoryId" validate:"omitempty,uuidv7"`
	CategorySlug *string `form:"categorySlug" validate:"omitempty,slug"`
}

type ProductVariantRequest struct {
	VariantId  *string           `json:"variantId,omitempty" validate:"omitempty,uuidv7"`
	Sku        string            `json:"sku" validate:"required,min=1,max=255"`
	Name       string            `json:"name" validate:"required,min=1,max=255"`
	Price      int64             `json:"price" validate:"gte=0"`
	Images     []string          `json:"images" validate:"omitempty,dive,url"`
	Attributes map[string]string `json:"attributes" validate:"omitempty"`
}

type CreateProductRequest struct {
	Name        string                   `json:"name" validate:"required,min=1,max=255"`
	Description *string                  `json:"description,omitempty" validate:"omitempty,min=1"`
	BasePrice   int64                    `json:"basePrice" validate:"gte=0"`
	Attributes  map[string]string        `json:"attributes" validate:"omitempty"`
	CategoryId  *string                  `json:"categoryId,omitempty" validate:"omitempty,uuidv7"`
	Variants    []*ProductVariantRequest `json:"variants" validate:"omitempty,dive"`
	Images      []string                 `json:"images" validate:"omitempty,dive,url"`
}

type GetProductByIdUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type GetProductBySlugUri struct {
	Slug string `uri:"slug" validate:"required,slug"`
}

type UpdateProductUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type UpdateProductRequest struct {
	Name        *string                  `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Description *string                  `json:"description,omitempty" validate:"omitempty,min=1"`
	BasePrice   *int64                   `json:"basePrice,omitempty" validate:"omitempty,gte=0"`
	Attributes  map[string]string        `json:"attributes" validate:"omitempty"`
	CategoryId  *string                  `json:"categoryId,omitempty" validate:"omitempty,uuidv7"`
	IsActive    *bool                    `json:"isActive,omitempty" validate:"omitempty"`
	Variants    []*ProductVariantRequest `json:"variants" validate:"omitempty,dive"`
	Images      []string                 `json:"images" validate:"omitempty,dive,url"`
}

type UpdateProductMapperRequest struct {
	ProductId string
	Request   UpdateProductRequest
}

type DeleteProductUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}
