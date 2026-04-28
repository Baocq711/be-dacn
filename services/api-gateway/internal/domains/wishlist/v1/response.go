package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetWishlistResponse struct {
	Items              []*WishlistItemResponse `json:"items"`
	PaginationResponse *dto.PaginationResponse `json:"paginationResponse"`
}

type WishlistItemResponse struct {
	WishlistId string     `json:"wishlistId"`
	ProductId  string     `json:"productId"`
	CreatedAt  *time.Time `json:"createdAt,omitempty"`
}
