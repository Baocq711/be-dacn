package dto

import grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type CreateReviewRequest struct {
	ProductId string   `validate:"required,uuidv7" mod:"trim"`
	OrderId   string   `validate:"required,uuidv7" mod:"trim"`
	Rating    int64    `validate:"required,gte=1,lte=5"`
	Comment   *string  `validate:"omitempty,max=5000" mod:"trim"`
	Images    []string `validate:"omitempty,dive,url" mod:"dive,trim"`
}

type GetReviewByIdRequest struct {
	ReviewId string `validate:"required,uuidv7" mod:"trim"`
}

type ListReviewsByProductIdRequest struct {
	PaginationRequest *grpcDto.PaginationRequest
	ProductId         string  `validate:"required,uuidv7" mod:"trim"`
	OrderBy           *string `validate:"omitempty,oneof=created_at updated_at" mod:"trim"`
}

type GetProductRatingStatsRequest struct {
	ProductId string `validate:"required,uuidv7" mod:"trim"`
}

type ApproveReviewRequest struct {
	ReviewId string `validate:"required,uuidv7" mod:"trim"`
}

type ModerateReviewRequest struct {
	ReviewId string  `validate:"required,uuidv7" mod:"trim"`
	Approved bool    `validate:"omitempty"`
	Reason   *string `validate:"omitempty" mod:"trim"`
}

type DeleteReviewRequest struct {
	ReviewId string `validate:"required,uuidv7" mod:"trim"`
}

type ListReviewsRequest struct {
	PaginationRequest *grpcDto.PaginationRequest
	ProductId         *string `validate:"omitempty,uuidv7" mod:"trim"`
	UserId            *string `validate:"omitempty,uuidv7" mod:"trim"`
	IsApproved        *bool   `validate:"omitempty"`
	Rating            *int64  `validate:"omitempty,gte=1,lte=5"`
	OrderBy           *string `validate:"omitempty,oneof=created_at updated_at" mod:"trim"`
}
