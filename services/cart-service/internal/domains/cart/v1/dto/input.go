package dto

import (
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type GetAllCartsInput struct {
	*grpcDto.PaginationRequest
	OrderBy *string
}

type GetCartInput struct {
	CartId *uuid.UUID
}

type AddToCartInput struct {
	CartId    *uuid.UUID
	VariantId uuid.UUID
	Quantity  int64
}

type UpdateCartItemInput struct {
	CartItemId uuid.UUID
	Quantity   int64
}

type RemoveFromCartInput struct {
	CartItemId uuid.UUID
}

type ClearCartInput struct {
	CartId *uuid.UUID
}

type GetCartForCheckoutInput struct {
	CartId uuid.UUID
	UserId uuid.UUID
}

type ClearCartAfterCheckoutInput struct {
	CartId uuid.UUID
	UserId uuid.UUID
}
