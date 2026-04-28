package v1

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
	Page    *int64 `form:"page" validate:"omitempty,min=1" mod:"default=1"`
	PerPage *int64 `form:"perPage" validate:"omitempty,min=1,max=100" mod:"default=10"`
}

type GetPointHistoryRequest struct {
	Uri   GetPointHistoryUri
	Query GetPointHistoryQuery
}

type EarnPointsBody struct {
	UserId        string  `json:"userId" validate:"required,uuidv7"`
	Points        int64   `json:"points" validate:"required,min=1"`
	ReferenceType *string `json:"referenceType,omitempty" validate:"omitempty,min=1,max=255"`
	ReferenceId   *string `json:"referenceId,omitempty" validate:"omitempty,uuidv7"`
	Description   *string `json:"description,omitempty" validate:"omitempty,max=1000"`
}

type EarnPointsRequest struct {
	Body EarnPointsBody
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

type RefundPointsBody struct {
	UserId        string `json:"userId" validate:"required,uuidv7"`
	ReferenceType string `json:"referenceType" validate:"required,min=1,max=255"`
	ReferenceId   string `json:"referenceId" validate:"required,uuidv7"`
}

type RefundPointsRequest struct {
	Body RefundPointsBody
}

type AdjustPointsBody struct {
	UserId      string  `json:"userId" validate:"required,uuidv7"`
	Points      int64   `json:"points" validate:"required"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=1000"`
}

type AdjustPointsRequest struct {
	Body AdjustPointsBody
}
