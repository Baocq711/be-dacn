package dto

import (
	"time"

	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type CreateReviewResponse struct {
	Review *Review
}

type GetReviewResponse struct {
	Review *Review
}

type ListReviewsResponse struct {
	Reviews            []*Review
	PaginationResponse *grpcDto.PaginationResponse
}

type GetProductRatingStatsResponse struct {
	AverageRating float64
	TotalReviews  int64
}

type ApproveReviewResponse struct {
	Review *Review
}

type ModerateReviewResponse struct {
	Review *Review
}

type Review struct {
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
