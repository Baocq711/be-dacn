package dto

import grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type GetAllCartsRequest struct {
	*grpcDto.PaginationRequest `json:"pagination,omitempty" field:"pagination"`
	OrderBy                    *string `json:"orderBy,omitempty" field:"orderBy" validate:"omitempty,oneof=created_at updated_at name status" mod:"trim"`
}

type GetCartRequest struct {
	CartId *string `json:"cartId,omitempty" field:"cartId" validate:"omitempty,uuidv7" mod:"trim"`
}

type AddToCartRequest struct {
	CartId    *string `json:"cartId,omitempty" field:"cartId" validate:"omitempty,uuidv7" mod:"trim"`
	VariantId string  `json:"variantId" field:"variantId" validate:"required,uuidv7" mod:"trim"`
	Quantity  int64   `json:"quantity" field:"quantity" validate:"required,gt=0"`
}

type UpdateCartItemRequest struct {
	CartItemId string `json:"cartItemId" field:"cartItemId" validate:"required,uuidv7" mod:"trim"`
	Quantity   int64  `json:"quantity" field:"quantity" validate:"required,gt=0"`
}

type RemoveFromCartRequest struct {
	CartItemId string `json:"cartItemId" field:"cartItemId" validate:"required,uuidv7" mod:"trim"`
}

type ClearCartRequest struct {
	CartId *string `json:"cartId,omitempty" field:"cartId" validate:"omitempty,uuidv7" mod:"trim"`
}

type GetCartForCheckoutRequest struct {
	CartId string `json:"cartId" field:"cartId" validate:"required,uuidv7" mod:"trim"`
	UserId string `json:"userId" field:"userId" validate:"required,uuidv7" mod:"trim"`
}

type ClearCartAfterCheckoutRequest struct {
	CartId string `json:"cartId" field:"cartId" validate:"required,uuidv7" mod:"trim"`
	UserId string `json:"userId" field:"userId" validate:"required,uuidv7" mod:"trim"`
}
