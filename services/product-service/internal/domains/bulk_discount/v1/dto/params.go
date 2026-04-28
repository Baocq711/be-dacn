package dto

import (
	promotionEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	"github.com/google/uuid"
)

type CreateBulkDiscountTierParams struct {
	ProductId     *uuid.UUID
	CategoryId    *uuid.UUID
	MinQuantity   int64
	DiscountType  promotionEnumV1.DiscountType
	DiscountValue int64
}

type GetBulkDiscountTierByIdParams struct {
	BulkDiscountTierId uuid.UUID
}

type ListBulkDiscountTiersParams struct {
	ProductId  *uuid.UUID
	CategoryId *uuid.UUID
	Offset     int64
	Limit      int64
}

type CountBulkDiscountTiersParams struct {
	ProductId  *uuid.UUID
	CategoryId *uuid.UUID
}

type UpdateBulkDiscountTierParams struct {
	BulkDiscountTierId uuid.UUID
	MinQuantity        *int64
	DiscountValue      *int64
	IsActive           *bool
}

type DeleteBulkDiscountTierParams struct {
	BulkDiscountTierId uuid.UUID
}

type GetBulkDiscountTiersForProductParams struct {
	ProductId uuid.UUID
}

type GetBestBulkDiscountForProductParams struct {
	ProductId uuid.UUID
	Quantity  int64
}
