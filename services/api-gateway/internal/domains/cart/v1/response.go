package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type CartResponse struct {
	CartId    string     `json:"cartId"`
	UserId    string     `json:"userId"`
	Name      string     `json:"name"`
	Status    string     `json:"status"`
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

type CartItemResponse struct {
	CartItemId string     `json:"cartItemId"`
	CartId     string     `json:"cartId"`
	VariantId  string     `json:"variantId"`
	Quantity   int64      `json:"quantity"`
	CreatedAt  *time.Time `json:"createdAt,omitempty"`
	UpdatedAt  *time.Time `json:"updatedAt,omitempty"`
}

type CartDetailResponse struct {
	Cart      *CartResponse       `json:"cart"`
	CartItems []*CartItemResponse `json:"cartItems"`
}

type GetAllCartsResponse struct {
	Carts              []*CartDetailResponse   `json:"carts"`
	PaginationResponse *dto.PaginationResponse `json:"pagination"`
}

type GetCartResponse struct {
	CartDetail *CartDetailResponse `json:"cartDetail"`
}

type AddToCartResponse struct {
	CartItem *CartItemResponse `json:"cartItem"`
}

type UpdateCartItemResponse struct {
	CartItem *CartItemResponse `json:"cartItem"`
}
