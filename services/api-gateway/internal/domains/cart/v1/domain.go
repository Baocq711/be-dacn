package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetAllCartsInput struct {
	*dto.PaginationRequest
	OrderBy *string
}

type GetCartInput struct {
	CartId *string
}

type AddToCartInput struct {
	CartId    *string
	VariantId string
	Quantity  int64
}

type UpdateCartItemInput struct {
	CartItemId string
	Quantity   int64
}

type RemoveFromCartInput struct {
	CartItemId string
}

type ClearCartInput struct {
	CartId *string
}

type Cart struct {
	CartId    string
	UserId    string
	Name      string
	Status    string
	CreatedAt *time.Time
	UpdatedAt *time.Time
}

type CartItem struct {
	CartItemId string
	CartId     string
	VariantId  string
	Quantity   int64
	CreatedAt  *time.Time
	UpdatedAt  *time.Time
}

type CartDetail struct {
	Cart      *Cart
	CartItems []*CartItem
}

type GetAllCartsResult struct {
	Carts              []*CartDetail
	PaginationResponse *dto.PaginationResponse
}

type GetCartResult struct {
	CartDetail *CartDetail
}

type AddToCartResult struct {
	CartItem *CartItem
}

type UpdateCartItemResult struct {
	CartItem *CartItem
}
