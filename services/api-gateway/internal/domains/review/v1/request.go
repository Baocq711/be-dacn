package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type CreateReviewUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type CreateReviewBody struct {
	OrderId string   `json:"orderId" validate:"required,uuidv7"`
	Rating  int64    `json:"rating" validate:"required,min=1,max=5"`
	Comment *string  `json:"comment,omitempty" validate:"omitempty,min=1"`
	Images  []string `json:"images" validate:"omitempty,dive,url"`
}

type CreateReviewRequest struct {
	Uri  CreateReviewUri
	Body CreateReviewBody
}

type GetReviewByIdUri struct {
	ReviewId string `uri:"reviewId" validate:"required,uuidv7"`
}

type GetReviewByIdRequest struct {
	Uri GetReviewByIdUri
}

type ListReviewsByProductIdUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type ListReviewsByProductIdQuery struct {
	*dto.PaginationRequest
	OrderBy *string `form:"orderBy" validate:"omitempty,oneof=rating created_at"`
}

type ListReviewsByProductIdRequest struct {
	Uri   ListReviewsByProductIdUri
	Query ListReviewsByProductIdQuery
}

type GetProductRatingStatsUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type GetProductRatingStatsRequest struct {
	Uri GetProductRatingStatsUri
}

type DeleteMyReviewUri struct {
	ReviewId string `uri:"reviewId" validate:"required,uuidv7"`
}

type DeleteMyReviewRequest struct {
	Uri DeleteMyReviewUri
}

type ListReviewsQuery struct {
	*dto.PaginationRequest
	ProductId  *string `form:"productId" validate:"omitempty,uuidv7"`
	UserId     *string `form:"userId" validate:"omitempty,uuidv7"`
	IsApproved *bool   `form:"isApproved" validate:"omitempty"`
	Rating     *int64  `form:"rating" validate:"omitempty,min=1,max=5"`
	OrderBy    *string `form:"orderBy" validate:"omitempty,oneof=rating created_at"`
}

type ListReviewsRequest struct {
	Query ListReviewsQuery
}

type ModerateReviewUri struct {
	ReviewId string `uri:"reviewId" validate:"required,uuidv7"`
}

type ModerateReviewBody struct {
	Approved bool    `json:"approved"`
	Reason   *string `json:"reason,omitempty" validate:"omitempty,min=1"`
}

type ModerateReviewRequest struct {
	Uri  ModerateReviewUri
	Body ModerateReviewBody
}

type DeleteReviewUri struct {
	ReviewId string `uri:"reviewId" validate:"required,uuidv7"`
}

type DeleteReviewRequest struct {
	Uri DeleteReviewUri
}
