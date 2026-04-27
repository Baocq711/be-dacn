package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type CreateReviewResponse struct {
	Review *ReviewResponse `json:"review"`
}

type GetReviewByIdResponse struct {
	Review *ReviewResponse `json:"review"`
}

type ListReviewsByProductIdResponse struct {
	Reviews            []*ReviewResponse       `json:"reviews"`
	PaginationResponse *dto.PaginationResponse `json:"paginationResponse"`
}

type GetProductRatingStatsResponse struct {
	AverageRating float64 `json:"averageRating"`
	TotalReviews  int64   `json:"totalReviews"`
}

type ListReviewsResponse struct {
	Reviews            []*ReviewResponse       `json:"reviews"`
	PaginationResponse *dto.PaginationResponse `json:"paginationResponse"`
}

type ModerateReviewResponse struct {
	Review *ReviewResponse `json:"review"`
}

type ReviewResponse struct {
	ReviewId   string     `json:"id"`
	ProductId  string     `json:"productId"`
	UserId     string     `json:"userId"`
	OrderId    string     `json:"orderId"`
	Rating     int64      `json:"rating"`
	Comment    *string    `json:"comment,omitempty"`
	Images     []string   `json:"images,omitempty"`
	IsApproved *bool      `json:"isApproved,omitempty"`
	CreatedAt  *time.Time `json:"createdAt,omitempty"`
	UpdatedAt  *time.Time `json:"updatedAt,omitempty"`
}
