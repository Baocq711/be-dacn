package dto

import grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type GetAllCartsRequest struct {
	*grpcDto.PaginationRequest `field:"paginationRequest"`
	OrderBy                    *string `field:"orderBy" validate:"omitempty,oneof=created_at updated_at name status" mod:"trim"`
}

type GetCartRequest struct {
	CartId *string `field:"cartId" validate:"omitempty,uuidv7" mod:"trim"`
}

type AddToCartRequest struct {
	CartId    *string `field:"cartId" validate:"omitempty,uuidv7" mod:"trim"`
	VariantId string  `field:"variantId" validate:"required,uuidv7" mod:"trim"`
	Quantity  int64   `field:"quantity" validate:"required,gt=0"`
}

type UpdateCartItemRequest struct {
	CartItemId string `field:"cartItemId" validate:"required,uuidv7" mod:"trim"`
	Quantity   int64  `field:"quantity" validate:"required,gt=0"`
}

type RemoveFromCartRequest struct {
	CartItemId string `field:"cartItemId" validate:"required,uuidv7" mod:"trim"`
}

type ClearCartRequest struct {
	CartId *string `field:"cartId" validate:"omitempty,uuidv7" mod:"trim"`
}

type GetCartForCheckoutRequest struct {
	CartId string `field:"cartId" validate:"required,uuidv7" mod:"trim"`
	UserId string `field:"userId" validate:"required,uuidv7" mod:"trim"`
}

type ClearCartAfterCheckoutRequest struct {
	CartId string `field:"cartId" validate:"required,uuidv7" mod:"trim"`
	UserId string `field:"userId" validate:"required,uuidv7" mod:"trim"`
}
