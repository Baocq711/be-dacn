package v1

import productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type HandlerMapper interface {
	// goverter:autoMap Request
	ToCreateReviewInput(*CreateReviewMapperRequest) *CreateReviewInput

	ToGetReviewByIdInput(*GetReviewByIdUri) *GetReviewByIdInput

	// goverter:autoMap Query
	ToListReviewsByProductIdInput(*ListReviewsByProductIdMapperRequest) *ListReviewsByProductIdInput

	ToGetProductRatingStatsInput(*GetProductRatingStatsUri) *GetProductRatingStatsInput
	ToDeleteMyReviewInput(*DeleteMyReviewUri) *DeleteReviewInput
	ToDeleteReviewInput(*DeleteReviewUri) *DeleteReviewInput
	ToListReviewsInput(*ListReviewsQuery) *ListReviewsInput

	// goverter:autoMap Request
	ToModerateReviewInput(*ModerateReviewMapperRequest) *ModerateReviewInput

	ToCreateReviewResponse(*CreateReviewResult) *CreateReviewResponse
	ToGetReviewByIdResponse(*GetReviewByIdResult) *GetReviewByIdResponse
	ToListReviewsByProductIdResponse(*ListReviewsByProductIdResult) *ListReviewsByProductIdResponse
	ToGetProductRatingStatsResponse(*GetProductRatingStatsResult) *GetProductRatingStatsResponse
	ToListReviewsResponse(*ListReviewsResult) *ListReviewsResponse
	ToModerateReviewResponse(*ModerateReviewResult) *ModerateReviewResponse

	reviewToResponse(*Review) *ReviewResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
type ClientMapper interface {
	ToCreateReviewRequest(*CreateReviewInput) *productv1.CreateReviewRequest
	ToGetReviewByIdRequest(*GetReviewByIdInput) *productv1.ReviewServiceGetReviewByIdRequest
	ToListReviewsByProductIdRequest(*ListReviewsByProductIdInput) *productv1.ListReviewsByProductIdRequest
	ToGetProductRatingStatsRequest(*GetProductRatingStatsInput) *productv1.GetProductRatingStatsRequest
	ToDeleteReviewRequest(*DeleteReviewInput) *productv1.DeleteReviewRequest
	ToManagementGetReviewByIdRequest(*GetReviewByIdInput) *productv1.ReviewManagementServiceGetReviewByIdRequest
	ToListReviewsRequest(*ListReviewsInput) *productv1.ListReviewsRequest
	ToModerateReviewRequest(*ModerateReviewInput) *productv1.ModerateReviewRequest

	ToCreateReviewResult(*productv1.CreateReviewResponse) *CreateReviewResult
	ToGetReviewByIdResult(*productv1.ReviewServiceGetReviewByIdResponse) *GetReviewByIdResult
	ToManagementGetReviewByIdResult(*productv1.ReviewManagementServiceGetReviewByIdResponse) *GetReviewByIdResult
	ToListReviewsByProductIdResult(*productv1.ListReviewsByProductIdResponse) *ListReviewsByProductIdResult
	ToGetProductRatingStatsResult(*productv1.GetProductRatingStatsResponse) *GetProductRatingStatsResult
	ToListReviewsResult(*productv1.ListReviewsResponse) *ListReviewsResult
	ToModerateReviewResult(*productv1.ModerateReviewResponse) *ModerateReviewResult

	reviewResponseToResult(*productv1.Review) *Review
}
