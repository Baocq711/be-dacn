package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type CreateReviewUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type CreateReviewRequest struct {
	OrderId string   `json:"orderId" validate:"required,uuidv7"`
	Rating  int64    `json:"rating" validate:"required,min=1,max=5"`
	Comment *string  `json:"comment,omitempty" validate:"omitempty,min=1"`
	Images  []string `json:"images" validate:"omitempty,dive,url"`
}

type CreateReviewMapperRequest struct {
	ProductId string
	Request   CreateReviewRequest
}

type GetReviewByIdUri struct {
	ReviewId string `uri:"reviewId" validate:"required,uuidv7"`
}

type ListReviewsByProductIdUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type ListReviewsByProductIdQuery struct {
	*dto.PaginationRequest
	OrderBy *string `form:"orderBy" validate:"omitempty,oneof=rating created_at"`
}

type ListReviewsByProductIdMapperRequest struct {
	ProductId string
	Query     ListReviewsByProductIdQuery
}

type GetProductRatingStatsUri struct {
	ProductId string `uri:"productId" validate:"required,uuidv7"`
}

type DeleteMyReviewUri struct {
	ReviewId string `uri:"reviewId" validate:"required,uuidv7"`
}

type DeleteReviewUri struct {
	ReviewId string `uri:"reviewId" validate:"required,uuidv7"`
}

type ListReviewsQuery struct {
	*dto.PaginationRequest
	ProductId  *string `form:"productId" validate:"omitempty,uuidv7"`
	UserId     *string `form:"userId" validate:"omitempty,uuidv7"`
	IsApproved *bool   `form:"isApproved" validate:"omitempty"`
	Rating     *int64  `form:"rating" validate:"omitempty,min=1,max=5"`
	OrderBy    *string `form:"orderBy" validate:"omitempty,oneof=rating created_at"`
}

type ModerateReviewUri struct {
	ReviewId string `uri:"reviewId" validate:"required,uuidv7"`
}

type ModerateReviewRequest struct {
	Approved bool    `json:"approved"`
	Reason   *string `json:"reason,omitempty" validate:"omitempty,min=1"`
}

type ModerateReviewMapperRequest struct {
	ReviewId string
	Request  ModerateReviewRequest
}
