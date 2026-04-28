package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type GetBulkDiscountTiersForProductUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type GetBulkDiscountTiersForProductRequest struct {
	Uri GetBulkDiscountTiersForProductUri
}

type ListBulkDiscountTiersQuery struct {
	*dto.PaginationRequest
	ProductId  *string `form:"productId" validate:"omitempty,uuidv7"`
	CategoryId *string `form:"categoryId" validate:"omitempty,uuidv7"`
}

type ListBulkDiscountTiersRequest struct {
	Query ListBulkDiscountTiersQuery
}

type CreateBulkDiscountTierBody struct {
	ProductId     *string `json:"productId,omitempty" validate:"omitempty,uuidv7"`
	CategoryId    *string `json:"categoryId,omitempty" validate:"omitempty,uuidv7"`
	MinQuantity   int64   `json:"minQuantity" validate:"required,min=1"`
	DiscountType  string  `json:"discountType" validate:"required"`
	DiscountValue int64   `json:"discountValue" validate:"required,min=1"`
}

type CreateBulkDiscountTierRequest struct {
	Body CreateBulkDiscountTierBody
}

type GetBulkDiscountTierByIdUri struct {
	BulkDiscountTierId string `uri:"bulkDiscountTierId" validate:"required,uuidv7"`
}

type GetBulkDiscountTierByIdRequest struct {
	Uri GetBulkDiscountTierByIdUri
}

type UpdateBulkDiscountTierUri struct {
	BulkDiscountTierId string `uri:"bulkDiscountTierId" validate:"required,uuidv7"`
}

type UpdateBulkDiscountTierBody struct {
	MinQuantity   *int64 `json:"minQuantity,omitempty" validate:"omitempty,min=1"`
	DiscountValue *int64 `json:"discountValue,omitempty" validate:"omitempty,min=1"`
	IsActive      *bool  `json:"isActive,omitempty" validate:"omitempty"`
}

type UpdateBulkDiscountTierRequest struct {
	Uri  UpdateBulkDiscountTierUri
	Body UpdateBulkDiscountTierBody
}

type DeleteBulkDiscountTierUri struct {
	BulkDiscountTierId string `uri:"bulkDiscountTierId" validate:"required,uuidv7"`
}

type DeleteBulkDiscountTierRequest struct {
	Uri DeleteBulkDiscountTierUri
}
