package dto

import (
	promotionEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type CreateBulkDiscountTierRequest struct {
	ProductId     *string                      `validate:"omitempty,uuidv7" mod:"trim"`
	CategoryId    *string                      `validate:"omitempty,uuidv7" mod:"trim"`
	MinQuantity   int64                        `validate:"gt=0"`
	DiscountType  promotionEnumV1.DiscountType `validate:"required,oneof=1 2"`
	DiscountValue int64                        `validate:"gt=0"`
}

type UpdateBulkDiscountTierRequest struct {
	BulkDiscountTierId string `validate:"required,uuidv7" mod:"trim"`
	MinQuantity        *int64 `validate:"omitempty,gt=0"`
	DiscountValue      *int64 `validate:"omitempty,gt=0"`
	IsActive           *bool  `validate:"omitempty"`
}

type GetBulkDiscountTierByIdRequest struct {
	BulkDiscountTierId string `validate:"required,uuidv7" mod:"trim"`
}

type ListBulkDiscountTiersRequest struct {
	PaginationRequest *grpcDto.PaginationRequest
	ProductId         *string `validate:"omitempty,uuidv7" mod:"trim"`
	CategoryId        *string `validate:"omitempty,uuidv7" mod:"trim"`
}

type DeleteBulkDiscountTierRequest struct {
	BulkDiscountTierId string `validate:"required,uuidv7" mod:"trim"`
}

type GetBulkDiscountTiersForProductRequest struct {
	ProductId string `validate:"required,uuidv7" mod:"trim"`
}

type CalculateBulkDiscountRequest struct {
	Items []*BulkDiscountItem `validate:"required,min=1,dive"`
}

type BulkDiscountItem struct {
	ProductId string `validate:"required,uuidv7" mod:"trim"`
	Quantity  int64  `validate:"gt=0"`
	UnitPrice int64  `validate:"gte=0"`
}
