package dto

type GetPointsBalanceRequest struct {
	UserId string `field:"userId" validate:"required,uuidv7"`
}

type GetPointHistoryRequest struct {
	UserId  string `field:"userId" validate:"required,uuidv7"`
	Page    *int64 `field:"page" validate:"omitempty,min=1"`
	PerPage *int64 `field:"perPage" validate:"omitempty,min=1,max=100"`
}

type EarnPointsRequest struct {
	UserId        string  `field:"userId" validate:"required,uuidv7"`
	Points        int64   `field:"points" validate:"required,min=1"`
	ReferenceType *string `field:"referenceType" validate:"omitempty"`
	ReferenceId   *string `field:"referenceId" validate:"omitempty,uuidv7"`
	Description   *string `field:"description" validate:"omitempty"`
}

type RedeemPointsRequest struct {
	UserId        string  `field:"userId" validate:"required,uuidv7"`
	Points        int64   `field:"points" validate:"required,min=1"`
	ReferenceType *string `field:"referenceType" validate:"omitempty"`
	ReferenceId   *string `field:"referenceId" validate:"omitempty,uuidv7"`
	Description   *string `field:"description" validate:"omitempty"`
}

type RefundPointsRequest struct {
	UserId        string `field:"userId" validate:"required,uuidv7"`
	ReferenceType string `field:"referenceType" validate:"required"`
	ReferenceId   string `field:"referenceId" validate:"required,uuidv7"`
}

type AdjustPointsRequest struct {
	UserId      string  `field:"userId" validate:"required,uuidv7"`
	Points      int64   `field:"points" validate:"required"`
	Description *string `field:"description" validate:"omitempty"`
}
