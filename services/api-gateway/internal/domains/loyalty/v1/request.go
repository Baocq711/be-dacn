package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type GetPointsBalanceUri struct {
	UserId string `uri:"userId" validate:"required,uuidv7"`
}

type GetPointsBalanceRequest struct {
	Uri GetPointsBalanceUri
}

type GetPointHistoryUri struct {
	UserId string `uri:"userId" validate:"required,uuidv7"`
}

type GetPointHistoryQuery struct {
	*dto.PaginationRequest
}

type GetPointHistoryRequest struct {
	Uri   GetPointHistoryUri
	Query GetPointHistoryQuery
}

type RedeemPointsBody struct {
	UserId        string  `json:"userId" validate:"required,uuidv7"`
	Points        int64   `json:"points" validate:"required,min=1"`
	ReferenceType *string `json:"referenceType,omitempty" validate:"omitempty,min=1,max=255"`
	ReferenceId   *string `json:"referenceId,omitempty" validate:"omitempty,uuidv7"`
	Description   *string `json:"description,omitempty" validate:"omitempty,max=1000"`
}

type RedeemPointsRequest struct {
	Body RedeemPointsBody
}

type AdjustPointsBody struct {
	UserId      string  `json:"userId" validate:"required,uuidv7"`
	Points      int64   `json:"points" validate:"required"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=1000"`
}

type AdjustPointsRequest struct {
	Body AdjustPointsBody
}
