package dto

type GetPointsBalanceRequest struct {
	UserId string `validate:"required,uuidv7"`
}

type GetPointHistoryRequest struct {
	UserId  string `validate:"required,uuidv7"`
	Page    *int64 `validate:"omitempty,min=1"`
	PerPage *int64 `validate:"omitempty,min=1,max=100"`
}

type EarnPointsRequest struct {
	UserId        string  `validate:"required,uuidv7"`
	Points        int64   `validate:"required,min=1"`
	ReferenceType *string `validate:"omitempty"`
	ReferenceId   *string `validate:"omitempty,uuidv7"`
	Description   *string `validate:"omitempty"`
}

type RedeemPointsRequest struct {
	UserId        string  `validate:"required,uuidv7"`
	Points        int64   `validate:"required,min=1"`
	ReferenceType *string `validate:"omitempty"`
	ReferenceId   *string `validate:"omitempty,uuidv7"`
	Description   *string `validate:"omitempty"`
}

type RefundPointsRequest struct {
	UserId        string `validate:"required,uuidv7"`
	ReferenceType string `validate:"required"`
	ReferenceId   string `validate:"required,uuidv7"`
}

type AdjustPointsRequest struct {
	UserId      string  `validate:"required,uuidv7"`
	Points      int64   `validate:"required"`
	Description *string `validate:"omitempty"`
}
