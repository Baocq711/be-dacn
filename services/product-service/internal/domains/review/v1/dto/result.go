package dto

import (
	"time"

	"github.com/google/uuid"
)

type ApproveReviewResult struct {
	ReviewId   uuid.UUID
	ProductId  uuid.UUID
	UserId     uuid.UUID
	OrderId    uuid.UUID
	Rating     int64
	Comment    *string
	Images     []string
	IsApproved bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type CreateReviewResult struct {
	ReviewId   uuid.UUID
	ProductId  uuid.UUID
	UserId     uuid.UUID
	OrderId    uuid.UUID
	Rating     int64
	Comment    *string
	Images     []string
	IsApproved bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type GetProductRatingStatsResult struct {
	AverageRating float64
	TotalReviews  int64
}

type GetReviewByIdResult struct {
	ReviewId   uuid.UUID
	ProductId  uuid.UUID
	UserId     uuid.UUID
	OrderId    uuid.UUID
	Rating     int64
	Comment    *string
	Images     []string
	IsApproved bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type ListApprovedReviewsByProductIdResult struct {
	ReviewId   uuid.UUID
	ProductId  uuid.UUID
	UserId     uuid.UUID
	OrderId    uuid.UUID
	Rating     int64
	Comment    *string
	Images     []string
	IsApproved bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type ModerateReviewResult struct {
	ReviewId   uuid.UUID
	ProductId  uuid.UUID
	UserId     uuid.UUID
	OrderId    uuid.UUID
	Rating     int64
	Comment    *string
	Images     []string
	IsApproved bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type ListReviewsResult struct {
	ReviewId   uuid.UUID
	ProductId  uuid.UUID
	UserId     uuid.UUID
	OrderId    uuid.UUID
	Rating     int64
	Comment    *string
	Images     []string
	IsApproved bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
