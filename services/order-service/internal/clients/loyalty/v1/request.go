package v1

import "github.com/google/uuid"

type EarnPointsRequest struct {
	UserId        uuid.UUID
	Points        int64
	ReferenceType string
	ReferenceId   uuid.UUID
	Description   string
}

type RefundPointsRequest struct {
	UserId        uuid.UUID
	ReferenceType string
	ReferenceId   uuid.UUID
}
