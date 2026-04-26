package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/loyalty/v1/enum"
	"github.com/google/uuid"
)

type PointTransaction struct {
	PointTransactionId uuid.UUID
	UserId             uuid.UUID
	Type               enum.PointTransactionType
	Points             int64
	BalanceAfter       int64
	ReferenceType      *string
	ReferenceId        *uuid.UUID
	Description        *string
	CreatedAt          time.Time
}

type GetPointsBalanceResponse struct {
	Points int64
}

type GetPointHistoryResponse struct {
	Transactions []*PointTransaction
	TotalItems   int64
	CurrentPage  int64
	PageSize     int64
	TotalPages   int64
}

type EarnPointsResponse struct {
	BalanceAfter int64
}

type RedeemPointsResponse struct {
	BalanceAfter int64
}

type RefundPointsResponse struct {
	BalanceAfter int64
}

type AdjustPointsResponse struct {
	BalanceAfter int64
}
