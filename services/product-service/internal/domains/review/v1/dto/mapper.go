package dto

import (
	"github.com/Baocq711/be-dacn/product-service/generated/sqlc"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
)

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:MapStringStringToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToMapStringString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
// goverter:extend BoolToBoolPtr
type HandlerMapper interface {
	ToCreateReviewRequest(*productv1.CreateReviewRequest) *CreateReviewRequest
	ToGetReviewByIdRequest(*productv1.ReviewServiceGetReviewByIdRequest) *GetReviewByIdRequest
	ToListReviewsByProductIdRequest(*productv1.ListReviewsByProductIdRequest) *ListReviewsByProductIdRequest
	ToGetProductRatingStatsRequest(*productv1.GetProductRatingStatsRequest) *GetProductRatingStatsRequest
	ToDeleteReviewRequest(*productv1.DeleteReviewRequest) *DeleteReviewRequest
	ToReviewManagementServiceGetReviewByIdRequest(*productv1.ReviewManagementServiceGetReviewByIdRequest) *GetReviewByIdRequest
	ToListReviewsRequest(*productv1.ListReviewsRequest) *ListReviewsRequest
	ToModerateReviewRequest(*productv1.ModerateReviewRequest) *ModerateReviewRequest

	// goverter:ignore UserId
	ToCreateReviewInput(*CreateReviewRequest) *CreateReviewInput
	ToGetReviewByIdInput(*GetReviewByIdRequest) *GetReviewByIdInput
	ToListReviewsByProductIdInput(*ListReviewsByProductIdRequest) *ListReviewsByProductIdInput
	ToGetProductRatingStatsInput(*GetProductRatingStatsRequest) *GetProductRatingStatsInput
	ToDeleteReviewInput(*DeleteReviewRequest) *DeleteReviewInput
	ToListReviewsInput(*ListReviewsRequest) *ListReviewsInput
	ToModerateReviewInput(*ModerateReviewRequest) *ModerateReviewInput

	ToCreateReviewResponse(*CreateReviewResponse) *productv1.CreateReviewResponse
	ToReviewServiceGetReviewByIdResponse(*GetReviewResponse) *productv1.ReviewServiceGetReviewByIdResponse
	ToReviewManagementServiceGetReviewByIdResponse(*GetReviewResponse) *productv1.ReviewManagementServiceGetReviewByIdResponse
	ToListReviewsByProductIdResponse(*ListReviewsResponse) *productv1.ListReviewsByProductIdResponse
	ToListReviewsResponse(*ListReviewsResponse) *productv1.ListReviewsResponse
	ToGetProductRatingStatsResponse(*GetProductRatingStatsResponse) *productv1.GetProductRatingStatsResponse
	ToModerateReviewResponse(*ModerateReviewResponse) *productv1.ModerateReviewResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:MapStringStringToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToMapStringString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type RepositoryMapper interface {
	ToApproveReviewParams(*ApproveReviewParams) *sqlc.ApproveReviewParams
	ToModerateReviewParams(*ModerateReviewParams) *sqlc.ModerateReviewParams
	ToCheckUserReviewedOrderParams(*CheckUserReviewedOrderParams) *sqlc.CheckUserReviewedOrderParams
	ToCountApprovedReviewsByProductIdParams(*CountApprovedReviewsByProductIdParams) *sqlc.CountApprovedReviewsByProductIdParams
	ToCountReviewsParams(*CountReviewsParams) *sqlc.CountReviewsParams
	ToCreateReviewParams(*CreateReviewParams) *sqlc.CreateReviewParams
	ToDeleteReviewParams(*DeleteReviewParams) *sqlc.DeleteReviewParams
	ToGetProductRatingStatsParams(*GetProductRatingStatsParams) *sqlc.GetProductRatingStatsParams
	ToGetReviewByIdParams(*GetReviewByIdParams) *sqlc.GetReviewByIdParams
	ToListApprovedReviewsByProductIdParams(*ListApprovedReviewsByProductIdParams) *sqlc.ListApprovedReviewsByProductIdParams
	ToListReviewsParams(*ListReviewsParams) *sqlc.ListReviewsParams

	ToApproveReviewResult(*sqlc.ApproveReviewRow) *ApproveReviewResult
	ToModerateReviewResult(*sqlc.ModerateReviewRow) *ModerateReviewResult
	ToCreateReviewResult(*sqlc.CreateReviewRow) *CreateReviewResult
	ToGetProductRatingStatsResult(*sqlc.GetProductRatingStatsRow) *GetProductRatingStatsResult
	ToGetReviewByIdResult(*sqlc.GetReviewByIdRow) *GetReviewByIdResult
	ToListApprovedReviewsByProductIdResult([]*sqlc.ListApprovedReviewsByProductIdRow) []*ListApprovedReviewsByProductIdResult
	ToListReviewsResult([]*sqlc.ListReviewsRow) []*ListReviewsResult
}
