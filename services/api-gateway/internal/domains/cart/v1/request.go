package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type GetAllCartsQuery struct {
	*dto.PaginationRequest
	OrderBy *string `form:"orderBy" validate:"omitempty,oneof=created_at updated_at name status" mod:"trim"`
}

type GetAllCartsRequest struct {
	Query GetAllCartsQuery
}

type GetCartUri struct {
	CartId string `uri:"cartId" validate:"required,uuidv7" mod:"trim"`
}

type GetCartRequest struct {
	Uri *GetCartUri
}

type AddToCartUri struct {
	CartId string `uri:"cartId" validate:"required,uuidv7" mod:"trim"`
}

type AddToCartBody struct {
	VariantId string `json:"variantId" validate:"required,uuidv7" mod:"trim"`
	Quantity  int64  `json:"quantity" validate:"required,gt=0"`
}

type AddToCartRequest struct {
	Uri  *AddToCartUri
	Body AddToCartBody
}

type UpdateCartItemUri struct {
	CartItemId string `uri:"cartItemId" validate:"required,uuidv7" mod:"trim"`
}

type UpdateCartItemBody struct {
	Quantity int64 `json:"quantity" validate:"required,gt=0"`
}

type UpdateCartItemRequest struct {
	Uri  UpdateCartItemUri
	Body UpdateCartItemBody
}

type RemoveFromCartUri struct {
	CartItemId string `uri:"cartItemId" validate:"required,uuidv7" mod:"trim"`
}

type RemoveFromCartRequest struct {
	Uri RemoveFromCartUri
}

type ClearCartUri struct {
	CartId string `uri:"cartId" validate:"required,uuidv7" mod:"trim"`
}

type ClearCartRequest struct {
	Uri *ClearCartUri
}
