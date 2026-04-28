package dto

import grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type GetAllCartsRequest struct {
	*grpcDto.PaginationRequest
	OrderBy *string `validate:"omitempty,oneof=created_at updated_at name status" mod:"trim"`
}

type GetCartRequest struct {
	CartId *string `validate:"omitempty,uuidv7" mod:"trim"`
}

type AddToCartRequest struct {
	CartId    *string `validate:"omitempty,uuidv7" mod:"trim"`
	VariantId string  `validate:"required,uuidv7" mod:"trim"`
	Quantity  int64   `validate:"required,gt=0"`
}

type UpdateCartItemRequest struct {
	CartItemId string `validate:"required,uuidv7" mod:"trim"`
	Quantity   int64  `validate:"required,gt=0"`
}

type RemoveFromCartRequest struct {
	CartItemId string `validate:"required,uuidv7" mod:"trim"`
}

type ClearCartRequest struct {
	CartId *string `validate:"omitempty,uuidv7" mod:"trim"`
}

type GetCartForCheckoutRequest struct {
	CartId string `validate:"required,uuidv7" mod:"trim"`
	UserId string `validate:"required,uuidv7" mod:"trim"`
}

type ClearCartAfterCheckoutRequest struct {
	CartId string `validate:"required,uuidv7" mod:"trim"`
	UserId string `validate:"required,uuidv7" mod:"trim"`
}
