package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type WishlistItem struct {
	WishlistId uuid.UUID
	ProductId  uuid.UUID
	CreatedAt  time.Time
}

type GetWishlistResponse struct {
	Items              []*WishlistItem
	PaginationResponse *dto.PaginationResponse
}
