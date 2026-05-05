package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/enum"
	"github.com/google/uuid"
)

type CartResult struct {
	CartId    uuid.UUID       `json:"cartId"`
	UserId    uuid.UUID       `json:"userId"`
	Name      string          `json:"name"`
	Status    enum.CartStatus `json:"status"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

type CartItemResult struct {
	CartItemId uuid.UUID `json:"cartItemId"`
	CartId     uuid.UUID `json:"cartId"`
	VariantId  uuid.UUID `json:"variantId"`
	Quantity   int64     `json:"quantity"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}
