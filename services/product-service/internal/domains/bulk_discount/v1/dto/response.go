package dto

import (
	"time"

	bulkDiscountEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/bulk_discount/v1/enum"
	promotionEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type CreateBulkDiscountTierResponse struct {
	BulkDiscountTier *BulkDiscountTier
}

type UpdateBulkDiscountTierResponse struct {
	BulkDiscountTier *BulkDiscountTier
}

type GetBulkDiscountTierByIdResponse struct {
	BulkDiscountTier *BulkDiscountTier
}

type ListBulkDiscountTiersResponse struct {
	BulkDiscountTiers  []*BulkDiscountTier
	PaginationResponse *grpcDto.PaginationResponse
}

type GetBulkDiscountTiersForProductResponse struct {
	BulkDiscountTiers []*BulkDiscountTier
}

type CalculateBulkDiscountResponse struct {
	Results []*BulkDiscountResult
}

type BulkDiscountTier struct {
	BulkDiscountTierId string
	TargetType         bulkDiscountEnumV1.BulkDiscountTargetType
	ProductId          *string
	CategoryId         *string
	MinQuantity        int64
	DiscountType       promotionEnumV1.DiscountType
	DiscountValue      int64
	IsActive           bool
	CreatedAt          *time.Time
	UpdatedAt          *time.Time
}

type BulkDiscountResult struct {
	ProductId      string
	DiscountAmount int64
}
