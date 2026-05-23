package v1

import authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/loyalty/v1:PointTransactionTypeProtoToString
type HandlerMapper interface {
	// goverter:autoMap Uri
	ToGetPointsBalanceInput(*GetPointsBalanceRequest) *GetPointsBalanceInput
	// goverter:autoMap Uri
	// goverter:autoMap Query
	ToGetPointHistoryInput(*GetPointHistoryRequest) *GetPointHistoryInput
	// goverter:autoMap Body
	ToRedeemPointsInput(*RedeemPointsRequest) *RedeemPointsInput
	// goverter:autoMap Body
	ToAdjustPointsInput(*AdjustPointsRequest) *AdjustPointsInput

	ToGetPointsBalanceResponse(*GetPointsBalanceResult) *GetPointsBalanceResponse
	ToGetPointHistoryResponse(*GetPointHistoryResult) *GetPointHistoryResponse
	ToRedeemPointsResponse(*RedeemPointsResult) *RedeemPointsResponse
	ToAdjustPointsResponse(*AdjustPointsResult) *AdjustPointsResponse

	pointTransactionToResponse(*PointTransaction) *PointTransactionResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/loyalty/v1:PointTransactionTypeProtoToString
type ClientMapper interface {
	ToGetPointsBalanceRequest(*GetPointsBalanceInput) *authv1.GetPointsBalanceRequest
	// goverter:map PaginationRequest.Page Page
	// goverter:map PaginationRequest.Limit PerPage
	ToGetPointHistoryRequest(*GetPointHistoryInput) *authv1.GetPointHistoryRequest
	ToRedeemPointsRequest(*RedeemPointsInput) *authv1.RedeemPointsRequest
	ToAdjustPointsRequest(*AdjustPointsInput) *authv1.AdjustPointsRequest

	ToGetPointsBalanceResult(*authv1.GetPointsBalanceResponse) *GetPointsBalanceResult
	// goverter:map . PaginationResponse | PointHistoryPaginationResponse
	ToGetPointHistoryResult(*authv1.GetPointHistoryResponse) *GetPointHistoryResult
	ToRedeemPointsResult(*authv1.RedeemPointsResponse) *RedeemPointsResult
	ToAdjustPointsResult(*authv1.AdjustPointsResponse) *AdjustPointsResult

	pointTransactionToResult(*authv1.PointTransaction) *PointTransaction
}
