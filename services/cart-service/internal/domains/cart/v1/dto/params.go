package dto

import (
	"github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/enum"
	"github.com/google/uuid"
)

type CreateCartParams struct {
	UserId uuid.UUID        `json:"userId"`
	Name   *string          `json:"name,omitempty"`
	Status *enum.CartStatus `json:"status,omitempty"`
}

type GetActiveCartByUserIdParams struct {
	UserId uuid.UUID `json:"userId"`
}

type GetCartByIdParams struct {
	CartId uuid.UUID `json:"cartId"`
}

type GetCartByIdAndUserIdParams struct {
	CartId uuid.UUID `json:"cartId"`
	UserId uuid.UUID `json:"userId"`
}

type CountCartsByUserIdParams struct {
	UserId uuid.UUID `json:"userId"`
}

type ListCartsByUserIdParams struct {
	UserId  uuid.UUID `json:"userId"`
	OrderBy *string   `json:"orderBy,omitempty"`
	Order   *string   `json:"order,omitempty"`
	Limit   int64     `json:"limit"`
	Offset  int64     `json:"offset"`
}

type GetCartItemsByCartIdParams struct {
	CartId uuid.UUID `json:"cartId"`
}

type UpsertCartItemParams struct {
	CartId    uuid.UUID `json:"cartId"`
	VariantId uuid.UUID `json:"variantId"`
	Quantity  int64     `json:"quantity"`
}

type GetCartItemByIdAndUserIdParams struct {
	CartItemId uuid.UUID `json:"cartItemId"`
	UserId     uuid.UUID `json:"userId"`
}

type UpdateCartItemQuantityByIdAndUserIdParams struct {
	CartItemId uuid.UUID `json:"cartItemId"`
	Quantity   int64     `json:"quantity"`
	UserId     uuid.UUID `json:"userId"`
}

type RemoveCartItemByIdAndUserIdParams struct {
	CartItemId uuid.UUID `json:"cartItemId"`
	UserId     uuid.UUID `json:"userId"`
}

type ClearCartByIdAndUserIdParams struct {
	CartId uuid.UUID `json:"cartId"`
	UserId uuid.UUID `json:"userId"`
}

type CheckoutCartByIdAndUserIdParams struct {
	CartId uuid.UUID `json:"cartId"`
	UserId uuid.UUID `json:"userId"`
}
