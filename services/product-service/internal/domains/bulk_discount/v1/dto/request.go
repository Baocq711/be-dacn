package dto

import (
	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type CreateBulkDiscountTierRequest struct {
	ProductId     *string
	CategoryId    *string
	MinQuantity   int64
	DiscountType  enum.DiscountType
	DiscountValue int64
}

type UpdateBulkDiscountTierRequest struct {
	BulkDiscountTierId string
	MinQuantity        *int64
	DiscountValue      *int64
	IsActive           *bool
}

type GetBulkDiscountTierByIdRequest struct {
	BulkDiscountTierId string
}

type ListBulkDiscountTiersRequest struct {
	PaginationRequest *dto.PaginationRequest
	ProductId         *string
	CategoryId        *string
}

type DeleteBulkDiscountTierRequest struct {
	BulkDiscountTierId string
}

type GetBulkDiscountTiersForProductRequest struct {
	ProductId string
}

type CalculateBulkDiscountRequest struct {
	Items []*BulkDiscountItem
}

type BulkDiscountItem struct {
	ProductId string
	Quantity  int64
	UnitPrice int64
}
