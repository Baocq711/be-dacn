package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetWishlistQuery struct {
	*dto.PaginationRequest
	OrderBy *string `form:"orderBy" validate:"omitempty,oneof=created_at"`
}

type AddToWishlistRequest struct {
	ProductIds []string `json:"productIds" validate:"required,dive,uuidv7"`
}

type RemoveFromWishlistRequest struct {
	ProductIds []string `json:"productIds" validate:"required,dive,uuidv7"`
}
