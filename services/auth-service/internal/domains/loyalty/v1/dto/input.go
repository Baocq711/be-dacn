package dto

import (
	"github.com/google/uuid"
)

type GetPointsBalanceInput struct {
	UserId uuid.UUID
}

type GetPointHistoryInput struct {
	UserId  uuid.UUID
	Page    *int64
	PerPage *int64
}

type EarnPointsInput struct {
	UserId        uuid.UUID
	Points        int64
	ReferenceType *string
	ReferenceId   *uuid.UUID
	Description   *string
}

type RedeemPointsInput struct {
	UserId        uuid.UUID
	Points        int64
	ReferenceType *string
	ReferenceId   *uuid.UUID
	Description   *string
}

type RefundPointsInput struct {
	UserId        uuid.UUID
	ReferenceType string
	ReferenceId   uuid.UUID
}

type AdjustPointsInput struct {
	UserId      uuid.UUID
	Points      int64
	Description *string
}
