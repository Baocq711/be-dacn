package dto

import grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"

type CreateReviewRequest struct {
	ProductId string   `field:"productId" validate:"required,uuidv7" mod:"trim"`
	OrderId   string   `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	Rating    int64    `field:"rating" validate:"required,gte=1,lte=5"`
	Comment   *string  `field:"comment" validate:"omitempty,max=5000" mod:"trim"`
	Images    []string `field:"images" validate:"omitempty,dive,url" mod:"dive,trim"`
}

type GetReviewByIdRequest struct {
	ReviewId string `field:"reviewId" validate:"required,uuidv7" mod:"trim"`
}

type ListReviewsByProductIdRequest struct {
	PaginationRequest *grpcDto.PaginationRequest `field:"paginationRequest"`
	ProductId         string                     `field:"productId" validate:"required,uuidv7" mod:"trim"`
	OrderBy           *string                    `field:"orderBy" validate:"omitempty,oneof=created_at updated_at" mod:"trim"`
}

type GetProductRatingStatsRequest struct {
	ProductId string `field:"productId" validate:"required,uuidv7" mod:"trim"`
}

type ApproveReviewRequest struct {
	ReviewId string `field:"reviewId" validate:"required,uuidv7" mod:"trim"`
}

type ModerateReviewRequest struct {
	ReviewId string  `field:"reviewId" validate:"required,uuidv7" mod:"trim"`
	Approved bool    `field:"approved" validate:"omitempty"`
	Reason   *string `field:"reason" validate:"omitempty" mod:"trim"`
}

type DeleteReviewRequest struct {
	ReviewId string `field:"reviewId" validate:"required,uuidv7" mod:"trim"`
}

type ListReviewsRequest struct {
	PaginationRequest *grpcDto.PaginationRequest `field:"paginationRequest"`
	ProductId         *string                    `field:"productId" validate:"omitempty,uuidv7" mod:"trim"`
	UserId            *string                    `field:"userId" validate:"omitempty,uuidv7" mod:"trim"`
	IsApproved        *bool                      `field:"isApproved" validate:"omitempty"`
	Rating            *int64                     `field:"rating" validate:"omitempty,gte=1,lte=5"`
	OrderBy           *string                    `field:"orderBy" validate:"omitempty,oneof=created_at updated_at" mod:"trim"`
}
