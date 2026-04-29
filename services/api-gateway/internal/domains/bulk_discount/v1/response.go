package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetBulkDiscountTiersForProductResponse struct {
	BulkDiscountTiers []*BulkDiscountTierResponse `json:"bulkDiscountTiers"`
}

type ListBulkDiscountTiersResponse struct {
	BulkDiscountTiers  []*BulkDiscountTierResponse `json:"bulkDiscountTiers"`
	PaginationResponse *dto.PaginationResponse     `json:"pagination"`
}

type CreateBulkDiscountTierResponse struct {
	BulkDiscountTier *BulkDiscountTierResponse `json:"bulkDiscountTier"`
}

type GetBulkDiscountTierByIdResponse struct {
	BulkDiscountTier *BulkDiscountTierResponse `json:"bulkDiscountTier"`
}

type UpdateBulkDiscountTierResponse struct {
	BulkDiscountTier *BulkDiscountTierResponse `json:"bulkDiscountTier"`
}

type BulkDiscountTierResponse struct {
	BulkDiscountTierId string     `json:"bulkDiscountTierId"`
	ProductId          *string    `json:"productId,omitempty"`
	CategoryId         *string    `json:"categoryId,omitempty"`
	MinQuantity        int64      `json:"minQuantity"`
	DiscountType       string     `json:"discountType"`
	DiscountValue      int64      `json:"discountValue"`
	IsActive           bool       `json:"isActive"`
	CreatedAt          *time.Time `json:"createdAt,omitempty"`
	UpdatedAt          *time.Time `json:"updatedAt,omitempty"`
}
