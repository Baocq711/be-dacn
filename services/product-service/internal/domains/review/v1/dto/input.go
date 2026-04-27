package dto

import (
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type CreateReviewInput struct {
	ProductId uuid.UUID
	UserId    uuid.UUID
	OrderId   uuid.UUID
	Rating    int64
	Comment   *string
	Images    []string
}
type GetReviewByIdInput struct {
	ReviewId uuid.UUID
}

type ListReviewsByProductIdInput struct {
	*dto.PaginationRequest
	OrderBy   *string
	ProductId uuid.UUID
}

type GetProductRatingStatsInput struct {
	ProductId uuid.UUID
}

type ApproveReviewInput struct {
	ReviewId uuid.UUID
}

type ModerateReviewInput struct {
	ReviewId uuid.UUID
	Approved bool
	Reason   *string
}

type DeleteReviewInput struct {
	ReviewId uuid.UUID
}

type ListReviewsInput struct {
	*dto.PaginationRequest
	ProductId  *uuid.UUID
	UserId     *uuid.UUID
	IsApproved *bool
	Rating     *int64
	OrderBy    *string
}
