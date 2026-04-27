package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetBulkDiscountTiersForProductInput struct {
	ProductId string
}

type GetBulkDiscountTiersForProductResult struct {
	BulkDiscountTiers []*BulkDiscountTier
}

type ListBulkDiscountTiersInput struct {
	*dto.PaginationRequest
	ProductId  *string
	CategoryId *string
}

type ListBulkDiscountTiersResult struct {
	BulkDiscountTiers  []*BulkDiscountTier
	PaginationResponse *dto.PaginationResponse
}

type CreateBulkDiscountTierInput struct {
	ProductId     *string
	CategoryId    *string
	MinQuantity   int64
	DiscountType  string
	DiscountValue int64
}

type CreateBulkDiscountTierResult struct {
	BulkDiscountTier *BulkDiscountTier
}

type GetBulkDiscountTierByIdInput struct {
	BulkDiscountTierId string
}

type GetBulkDiscountTierByIdResult struct {
	BulkDiscountTier *BulkDiscountTier
}

type UpdateBulkDiscountTierInput struct {
	BulkDiscountTierId string
	MinQuantity        *int64
	DiscountValue      *int64
	IsActive           *bool
}

type UpdateBulkDiscountTierResult struct {
	BulkDiscountTier *BulkDiscountTier
}

type DeleteBulkDiscountTierInput struct {
	BulkDiscountTierId string
}

type BulkDiscountTier struct {
	BulkDiscountTierId string
	ProductId          *string
	CategoryId         *string
	MinQuantity        int64
	DiscountType       string
	DiscountValue      int64
	IsActive           bool
	CreatedAt          *time.Time
	UpdatedAt          *time.Time
}
