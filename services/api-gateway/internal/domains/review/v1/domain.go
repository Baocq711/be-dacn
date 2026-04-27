package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type CreateReviewInput struct {
	ProductId string
	OrderId   string
	Rating    int64
	Comment   *string
	Images    []string
}

type CreateReviewResult struct {
	Review *Review
}

type GetReviewByIdInput struct {
	ReviewId string
}

type GetReviewByIdResult struct {
	Review *Review
}

type ListReviewsByProductIdInput struct {
	ProductId string
	*dto.PaginationRequest
	OrderBy *string
}

type ListReviewsByProductIdResult struct {
	Reviews            []*Review
	PaginationResponse *dto.PaginationResponse
}

type GetProductRatingStatsInput struct {
	ProductId string
}

type GetProductRatingStatsResult struct {
	AverageRating float64
	TotalReviews  int64
}

type DeleteReviewInput struct {
	ReviewId string
}

type ListReviewsInput struct {
	*dto.PaginationRequest
	ProductId  *string
	UserId     *string
	IsApproved *bool
	Rating     *int64
	OrderBy    *string
}

type ListReviewsResult struct {
	Reviews            []*Review
	PaginationResponse *dto.PaginationResponse
}

type ModerateReviewInput struct {
	ReviewId string
	Approved bool
	Reason   *string
}

type ModerateReviewResult struct {
	Review *Review
}

type Review struct {
	ReviewId   string
	ProductId  string
	UserId     string
	OrderId    string
	Rating     int64
	Comment    *string
	Images     []string
	IsApproved *bool
	CreatedAt  *time.Time
	UpdatedAt  *time.Time
}
