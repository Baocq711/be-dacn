package dto

import (
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type GetAllCartsInput struct {
	*grpcDto.PaginationRequest `json:"pagination,omitempty"`
	OrderBy                    *string `json:"orderBy,omitempty"`
}

type GetCartInput struct {
	CartId *uuid.UUID `json:"cartId,omitempty"`
}

type AddToCartInput struct {
	CartId    *uuid.UUID `json:"cartId,omitempty"`
	VariantId uuid.UUID  `json:"variantId"`
	Quantity  int64      `json:"quantity"`
}

type UpdateCartItemInput struct {
	CartItemId uuid.UUID `json:"cartItemId"`
	Quantity   int64     `json:"quantity"`
}

type RemoveFromCartInput struct {
	CartItemId uuid.UUID `json:"cartItemId"`
}

type ClearCartInput struct {
	CartId *uuid.UUID `json:"cartId,omitempty"`
}

type GetCartForCheckoutInput struct {
	CartId uuid.UUID `json:"cartId"`
	UserId uuid.UUID `json:"userId"`
}

type ClearCartAfterCheckoutInput struct {
	CartId uuid.UUID `json:"cartId"`
	UserId uuid.UUID `json:"userId"`
}
