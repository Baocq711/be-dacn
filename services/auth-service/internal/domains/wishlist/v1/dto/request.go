package dto

import "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type GetWishlistRequest struct {
	*dto.PaginationRequest
	OrderBy *string `validate:"omitempty,oneof=created_at" mod:"trim"`
}

type AddToWishlistRequest struct {
	ProductIds []string `validate:"required,uuidv7" mod:"trim"`
}

type RemoveFromWishlistRequest struct {
	ProductIds []string `validate:"required,uuidv7" mod:"trim"`
}
