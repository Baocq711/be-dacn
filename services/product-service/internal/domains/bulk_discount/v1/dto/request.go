package dto

import (
	promotionEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type CreateBulkDiscountTierRequest struct {
	ProductId     *string                      `field:"productId" validate:"omitempty,uuidv7" mod:"trim"`
	CategoryId    *string                      `field:"categoryId" validate:"omitempty,uuidv7" mod:"trim"`
	MinQuantity   int64                        `field:"minQuantity" validate:"gt=0"`
	DiscountType  promotionEnumV1.DiscountType `field:"discountType" validate:"required,oneof=1 2"`
	DiscountValue int64                        `field:"discountValue" validate:"gt=0"`
}

type UpdateBulkDiscountTierRequest struct {
	BulkDiscountTierId string `field:"bulkDiscountTierId" validate:"required,uuidv7" mod:"trim"`
	MinQuantity        *int64 `field:"minQuantity" validate:"omitempty,gt=0"`
	DiscountValue      *int64 `field:"discountValue" validate:"omitempty,gt=0"`
	IsActive           *bool  `field:"isActive" validate:"omitempty"`
}

type GetBulkDiscountTierByIdRequest struct {
	BulkDiscountTierId string `field:"bulkDiscountTierId" validate:"required,uuidv7" mod:"trim"`
}

type ListBulkDiscountTiersRequest struct {
	PaginationRequest *grpcDto.PaginationRequest `field:"paginationRequest"`
	ProductId         *string                    `field:"productId" validate:"omitempty,uuidv7" mod:"trim"`
	CategoryId        *string                    `field:"categoryId" validate:"omitempty,uuidv7" mod:"trim"`
}

type DeleteBulkDiscountTierRequest struct {
	BulkDiscountTierId string `field:"bulkDiscountTierId" validate:"required,uuidv7" mod:"trim"`
}

type GetBulkDiscountTiersForProductRequest struct {
	ProductId string `field:"productId" validate:"required,uuidv7" mod:"trim"`
}

type CalculateBulkDiscountRequest struct {
	Items []*BulkDiscountItem `field:"items" validate:"required,min=1,dive"`
}

type BulkDiscountItem struct {
	ProductId string `field:"productId" validate:"required,uuidv7" mod:"trim"`
	Quantity  int64  `field:"quantity" validate:"gt=0"`
	UnitPrice int64  `field:"unitPrice" validate:"gte=0"`
}
