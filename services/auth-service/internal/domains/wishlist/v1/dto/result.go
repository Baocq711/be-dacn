package dto

import (
	"time"

	"github.com/google/uuid"
)

type GetWishlistByUserIdResult struct {
	WishlistId uuid.UUID
	ProductId  uuid.UUID
	CreatedAt  time.Time
}
