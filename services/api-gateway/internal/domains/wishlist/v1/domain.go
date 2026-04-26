package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetWishlistInput struct {
	*dto.PaginationRequest
	OrderBy *string
}

type GetWishlistResult struct {
	Items              []*WishlistItemResult
	PaginationResponse *dto.PaginationResponse
}

type WishlistItemResult struct {
	WishlistId string
	ProductId  string
	CreatedAt  *time.Time
}

type AddToWishlistInput struct {
	ProductIds []string
}

type RemoveFromWishlistInput struct {
	ProductIds []string
}
