package dto

import (
	"github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/enum"
	"github.com/google/uuid"
)

type CreateCartParams struct {
	UserId uuid.UUID
	Name   *string
	Status *enum.CartStatus
}

type GetActiveCartByUserIdParams struct {
	UserId uuid.UUID
}

type GetCartByIdParams struct {
	CartId uuid.UUID
}

type GetCartByIdAndUserIdParams struct {
	CartId uuid.UUID
	UserId uuid.UUID
}

type CountCartsByUserIdParams struct {
	UserId uuid.UUID
}

type ListCartsByUserIdParams struct {
	UserId  uuid.UUID
	OrderBy *string
	Order   *string
	Limit   int64
	Offset  int64
}

type GetCartItemsByCartIdParams struct {
	CartId uuid.UUID
}

type UpsertCartItemParams struct {
	CartId    uuid.UUID
	VariantId uuid.UUID
	Quantity  int64
}

type GetCartItemByIdAndUserIdParams struct {
	CartItemId uuid.UUID
	UserId     uuid.UUID
}

type UpdateCartItemQuantityByIdAndUserIdParams struct {
	CartItemId uuid.UUID
	Quantity   int64
	UserId     uuid.UUID
}

type RemoveCartItemByIdAndUserIdParams struct {
	CartItemId uuid.UUID
	UserId     uuid.UUID
}

type ClearCartByIdAndUserIdParams struct {
	CartId uuid.UUID
	UserId uuid.UUID
}

type CheckoutCartByIdAndUserIdParams struct {
	CartId uuid.UUID
	UserId uuid.UUID
}
