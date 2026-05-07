package v1

import (
	"time"

	"github.com/google/uuid"
)

type Cart struct {
	CartId    uuid.UUID
	UserId    uuid.UUID
	Name      string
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

type GetCartForCheckoutResponse struct {
	CartDetail *CartDetail
}
