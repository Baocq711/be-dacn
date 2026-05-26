package dto

import "github.com/google/uuid"

type ApproveReviewParams struct {
	ReviewId uuid.UUID
}

type ModerateReviewParams struct {
	ReviewId uuid.UUID
	Approved bool
}

type CheckUserReviewedOrderParams struct {
	UserId    uuid.UUID
	OrderId   uuid.UUID
	ProductId uuid.UUID
}

type CountApprovedReviewsByProductIdParams struct {
	ProductId uuid.UUID
}

type CreateReviewParams struct {
	ProductId uuid.UUID
	UserId    uuid.UUID
	OrderId   uuid.UUID
	Comment   *string
	Images    []string
	Rating    int64
}

type DeleteReviewParams struct {
	ReviewId uuid.UUID
}

type GetProductRatingStatsParams struct {
	ProductId uuid.UUID
}

type GetReviewByIdParams struct {
	ReviewId uuid.UUID
}

type ListApprovedReviewsByProductIdParams struct {
	ProductId uuid.UUID
	OrderBy   *string
	Order     *string
	Offset    int64
	Limit     int64
}

type ListReviewsParams struct {
	ProductId  *uuid.UUID
	UserId     *uuid.UUID
	IsApproved *bool
	Rating     *int64
	OrderBy    *string
	Order      *string
	Offset     int64
	Limit      int64
}

type CountReviewsParams struct {
	ProductId  *uuid.UUID
	UserId     *uuid.UUID
	IsApproved *bool
	Rating     *int64
}
