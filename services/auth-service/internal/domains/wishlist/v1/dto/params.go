package dto

import (
	"github.com/google/uuid"
)

type GetWishlistByUserIdParams struct {
	UserId  uuid.UUID
	OrderBy *string
	Order   *string
	Offset  int64
	Limit   int64
}

type CountWishlistByUserIdParams struct {
	UserId uuid.UUID
}

type AddToWishlistParams struct {
	UserId     uuid.UUID
	ProductIds []uuid.UUID
}

type RemoveFromWishlistParams struct {
	UserId     uuid.UUID
	ProductIds []uuid.UUID
}
