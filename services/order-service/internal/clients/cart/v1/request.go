package v1

import "github.com/google/uuid"

type GetCartForCheckoutRequest struct {
	CartId uuid.UUID
	UserId uuid.UUID
}

type ClearCartAfterCheckoutRequest struct {
	CartId uuid.UUID
	UserId uuid.UUID
}
