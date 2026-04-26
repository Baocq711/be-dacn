package dto

import (
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type GetWishlistInput struct {
	*dto.PaginationRequest
	OrderBy *string
}

type AddToWishlistInput struct {
	ProductIds []uuid.UUID
}

type RemoveFromWishlistInput struct {
	ProductIds []uuid.UUID
}
