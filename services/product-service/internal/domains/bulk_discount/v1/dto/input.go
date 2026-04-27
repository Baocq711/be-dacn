package dto

import (
	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type CreateBulkDiscountTierInput struct {
	ProductId     *uuid.UUID
	CategoryId    *uuid.UUID
	MinQuantity   int64
	DiscountType  enum.DiscountType
	DiscountValue int64
}

type UpdateBulkDiscountTierInput struct {
	BulkDiscountTierId uuid.UUID
	MinQuantity        *int64
	DiscountValue      *int64
	IsActive           *bool
}

type GetBulkDiscountTierByIdInput struct {
	BulkDiscountTierId uuid.UUID
}

type ListBulkDiscountTiersInput struct {
	PaginationRequest *dto.PaginationRequest
	ProductId         *uuid.UUID
	CategoryId        *uuid.UUID
}

type DeleteBulkDiscountTierInput struct {
	BulkDiscountTierId uuid.UUID
}

type GetBulkDiscountTiersForProductInput struct {
	ProductId uuid.UUID
}

type CalculateBulkDiscountInput struct {
	Items []*BulkDiscountItemInput
}

type BulkDiscountItemInput struct {
	ProductId uuid.UUID
	Quantity  int64
	UnitPrice int64
}
