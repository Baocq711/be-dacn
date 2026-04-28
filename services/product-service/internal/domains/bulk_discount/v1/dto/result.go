package dto

import (
	"time"

	promotionEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	"github.com/google/uuid"
)

type CreateBulkDiscountTierResult struct {
	BulkDiscountTierId uuid.UUID
	ProductId          *uuid.UUID
	CategoryId         *uuid.UUID
	MinQuantity        int64
	DiscountType       promotionEnumV1.DiscountType
	DiscountValue      int64
	IsActive           bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type GetBulkDiscountTierByIdResult struct {
	BulkDiscountTierId uuid.UUID
	ProductId          *uuid.UUID
	CategoryId         *uuid.UUID
	MinQuantity        int64
	DiscountType       promotionEnumV1.DiscountType
	DiscountValue      int64
	IsActive           bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type ListBulkDiscountTiersResult struct {
	BulkDiscountTierId uuid.UUID
	ProductId          *uuid.UUID
	CategoryId         *uuid.UUID
	MinQuantity        int64
	DiscountType       promotionEnumV1.DiscountType
	DiscountValue      int64
	IsActive           bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type UpdateBulkDiscountTierResult struct {
	BulkDiscountTierId uuid.UUID
	ProductId          *uuid.UUID
	CategoryId         *uuid.UUID
	MinQuantity        int64
	DiscountType       promotionEnumV1.DiscountType
	DiscountValue      int64
	IsActive           bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type GetBulkDiscountTiersForProductResult struct {
	BulkDiscountTierId uuid.UUID
	ProductId          *uuid.UUID
	CategoryId         *uuid.UUID
	MinQuantity        int64
	DiscountType       promotionEnumV1.DiscountType
	DiscountValue      int64
	IsActive           bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type GetBestBulkDiscountForProductResult struct {
	BulkDiscountTierId uuid.UUID
	ProductId          *uuid.UUID
	CategoryId         *uuid.UUID
	MinQuantity        int64
	DiscountType       promotionEnumV1.DiscountType
	DiscountValue      int64
	IsActive           bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}
