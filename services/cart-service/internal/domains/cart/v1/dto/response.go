package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/enum"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type Cart struct {
	CartId    uuid.UUID       `json:"cartId"`
	UserId    uuid.UUID       `json:"userId"`
	Name      string          `json:"name"`
	Status    enum.CartStatus `json:"status"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

type CartItem struct {
	CartItemId uuid.UUID `json:"cartItemId"`
	CartId     uuid.UUID `json:"cartId"`
	VariantId  uuid.UUID `json:"variantId"`
	Quantity   int64     `json:"quantity"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type CartDetail struct {
	Cart      *Cart       `json:"cart"`
	CartItems []*CartItem `json:"cartItems"`
}

type GetAllCartsResponse struct {
	Carts              []*CartDetail               `json:"carts"`
	PaginationResponse *grpcDto.PaginationResponse `json:"paginationResponse"`
}

type GetCartResponse struct {
	CartDetail *CartDetail `json:"cartDetail"`
}

type AddToCartResponse struct {
	CartItem *CartItem `json:"cartItem"`
}

type UpdateCartItemResponse struct {
	CartItem *CartItem `json:"cartItem"`
}

type GetCartForCheckoutResponse struct {
	CartDetail *CartDetail `json:"cartDetail"`
}
