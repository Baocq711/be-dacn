package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type GetWishlistQuery struct {
	*dto.PaginationRequest
	OrderBy *string `form:"orderBy" validate:"omitempty,oneof=created_at"`
}

type GetWishlistRequest struct {
	Query GetWishlistQuery
}

type AddToWishlistBody struct {
	ProductIds []string `json:"productIds" validate:"required,min=1,dive,uuidv7" mod:"dive,trim"`
}

type AddToWishlistRequest struct {
	Body AddToWishlistBody
}

type RemoveFromWishlistBody struct {
	ProductIds []string `json:"productIds" validate:"required,min=1,dive,uuidv7"`
}

type RemoveFromWishlistRequest struct {
	Body RemoveFromWishlistBody
}
