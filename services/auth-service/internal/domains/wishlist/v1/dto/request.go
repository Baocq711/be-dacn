package dto

import "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type GetWishlistRequest struct {
	*dto.PaginationRequest `field:"pagination"`
	OrderBy                *string `field:"orderBy" validate:"omitempty,oneof=created_at" mod:"trim"`
}

type AddToWishlistRequest struct {
	ProductIds []string `field:"productIds" validate:"required,dive,required,uuidv7" mod:"trim"`
}

type RemoveFromWishlistRequest struct {
	ProductIds []string `field:"productIds" validate:"required,dive,required,uuidv7" mod:"trim"`
}
