package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/enum"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type Cart struct {
	CartId    uuid.UUID
	UserId    uuid.UUID
	Name      string
	Status    enum.CartStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CartItem struct {
	CartItemId uuid.UUID
	CartId     uuid.UUID
	VariantId  uuid.UUID
	Quantity   int64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type CartDetail struct {
	Cart      *Cart
	CartItems []*CartItem
}

type GetAllCartsResponse struct {
	Carts              []*CartDetail
	PaginationResponse *grpcDto.PaginationResponse
}

type GetCartResponse struct {
	CartDetail *CartDetail
}

type AddToCartResponse struct {
	CartItem *CartItem
}

type UpdateCartItemResponse struct {
	CartItem *CartItem
}

type GetCartForCheckoutResponse struct {
	CartDetail *CartDetail
}
