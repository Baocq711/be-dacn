package dto

import (
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/loyalty/v1/enum"
	"github.com/google/uuid"
)

type GetUserLoyaltyPointsParams struct {
	UserId uuid.UUID
}

type UpdateUserLoyaltyPointsParams struct {
	UserId uuid.UUID
	Points int64
}

type CreatePointTransactionParams struct {
	UserId        uuid.UUID
	Type          enum.PointTransactionType
	Points        int64
	BalanceAfter  int64
	ReferenceType *string
	ReferenceId   *uuid.UUID
	Description   *string
}

type ListPointTransactionsParams struct {
	UserId uuid.UUID
	Limit  int32
	Offset int32
}

type CountPointTransactionsParams struct {
	UserId uuid.UUID
}

type GetPointTransactionByReferenceParams struct {
	ReferenceType *string
	ReferenceId   *uuid.UUID
	Type          enum.PointTransactionType
}
