package v1

import "time"

type GetPointsBalanceInput struct {
	UserId string
}

type GetPointsBalanceResult struct {
	Points int64
}

type GetPointHistoryInput struct {
	UserId  string
	Page    *int64
	PerPage *int64
}

type GetPointHistoryResult struct {
	Transactions []*PointTransaction
	TotalItems   int64
	CurrentPage  int64
	PageSize     int64
	TotalPages   int64
}

type EarnPointsInput struct {
	UserId        string
	Points        int64
	ReferenceType *string
	ReferenceId   *string
	Description   *string
}

type EarnPointsResult struct {
	BalanceAfter int64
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

type RefundPointsInput struct {
	UserId        string
	ReferenceType string
	ReferenceId   string
}

type RefundPointsResult struct {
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
