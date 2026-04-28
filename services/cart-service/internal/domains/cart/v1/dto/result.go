package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/enum"
	"github.com/google/uuid"
)

type CartResult struct {
	CartId    uuid.UUID
	UserId    uuid.UUID
	Name      string
	Status    enum.CartStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CartItemResult struct {
	CartItemId uuid.UUID
	CartId     uuid.UUID
	VariantId  uuid.UUID
	Quantity   int64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
