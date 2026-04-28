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
	Items              []*WishlistItem
	PaginationResponse *dto.PaginationResponse
}

type WishlistItem struct {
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
