package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/loyalty/v1/enum"
	"github.com/google/uuid"
)

type CreatePointTransactionResult struct {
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

type ListPointTransactionsResult struct {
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

type GetPointTransactionByReferenceResult struct {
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
