package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetPointsBalanceInput struct {
	UserId string
}

type GetPointsBalanceResult struct {
	Points int64
}

type GetPointHistoryInput struct {
	UserId string
	*dto.PaginationRequest
}

type GetPointHistoryResult struct {
	Transactions       []*PointTransaction
	PaginationResponse *dto.PaginationResponse
}

type RedeemPointsInput struct {
	UserId        string
	Points        int64
	ReferenceType *string
	ReferenceId   *string
	Description   *string
}

type RedeemPointsResult struct {
	BalanceAfter int64
}

type AdjustPointsInput struct {
	UserId      string
	Points      int64
	Description *string
}

type AdjustPointsResult struct {
	BalanceAfter int64
}

type PointTransaction struct {
	PointTransactionId string
	UserId             string
	Type               string
	Points             int64
	BalanceAfter       int64
	ReferenceType      *string
	ReferenceId        *string
	Description        *string
	CreatedAt          *time.Time
}
