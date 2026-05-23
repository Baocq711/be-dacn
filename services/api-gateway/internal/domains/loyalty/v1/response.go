package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetPointsBalanceResponse struct {
	Points int64 `json:"points"`
}

type GetPointHistoryResponse struct {
	Transactions       []*PointTransactionResponse `json:"transactions"`
	PaginationResponse *dto.PaginationResponse     `json:"pagination"`
}

type RedeemPointsResponse struct {
	BalanceAfter int64 `json:"balanceAfter"`
}

type AdjustPointsResponse struct {
	BalanceAfter int64 `json:"balanceAfter"`
}

type PointTransactionResponse struct {
	PointTransactionId string     `json:"pointTransactionId"`
	UserId             string     `json:"userId"`
	Type               string     `json:"type"`
	Points             int64      `json:"points"`
	BalanceAfter       int64      `json:"balanceAfter"`
	ReferenceType      *string    `json:"referenceType,omitempty"`
	ReferenceId        *string    `json:"referenceId,omitempty"`
	Description        *string    `json:"description,omitempty"`
	CreatedAt          *time.Time `json:"createdAt,omitempty"`
}
