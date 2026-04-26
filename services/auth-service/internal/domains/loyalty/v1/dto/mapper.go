package dto

import (
	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
)

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend EnumToProtoPointTransactionType
// goverter:extend ProtoToEnumPointTransactionType
// goverter:extend StringPtrToUUIDPtr
// goverter:extend UUIDPtrToStringPtr
type HandlerMapper interface {
	ToGetPointsBalanceRequest(*authv1.GetPointsBalanceRequest) *GetPointsBalanceRequest
	ToGetPointHistoryRequest(*authv1.GetPointHistoryRequest) *GetPointHistoryRequest
	ToEarnPointsRequest(*authv1.EarnPointsRequest) *EarnPointsRequest
	ToRedeemPointsRequest(*authv1.RedeemPointsRequest) *RedeemPointsRequest
	ToRefundPointsRequest(*authv1.RefundPointsRequest) *RefundPointsRequest
	ToAdjustPointsRequest(*authv1.AdjustPointsRequest) *AdjustPointsRequest

	ToGetPointsBalanceInput(*GetPointsBalanceRequest) *GetPointsBalanceInput
	ToGetPointHistoryInput(*GetPointHistoryRequest) *GetPointHistoryInput
	ToEarnPointsInput(*EarnPointsRequest) *EarnPointsInput
	ToRedeemPointsInput(*RedeemPointsRequest) *RedeemPointsInput
	ToRefundPointsInput(*RefundPointsRequest) *RefundPointsInput
	ToAdjustPointsInput(*AdjustPointsRequest) *AdjustPointsInput

	ToGetPointsBalanceResponse(*GetPointsBalanceResponse) *authv1.GetPointsBalanceResponse
	ToGetPointHistoryResponse(*GetPointHistoryResponse) *authv1.GetPointHistoryResponse
	ToEarnPointsResponse(*EarnPointsResponse) *authv1.EarnPointsResponse
	ToRedeemPointsResponse(*RedeemPointsResponse) *authv1.RedeemPointsResponse
	ToRefundPointsResponse(*RefundPointsResponse) *authv1.RefundPointsResponse
	ToAdjustPointsResponse(*AdjustPointsResponse) *authv1.AdjustPointsResponse

	// goverter:map Type | EnumToProtoPointTransactionType
	toProtoPointTransaction(*PointTransaction) *authv1.PointTransaction
	toProtoPointTransactions([]*PointTransaction) []*authv1.PointTransaction
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend StringPtrToUUIDPtr
// goverter:extend UUIDPtrToStringPtr
type RepositoryMapper interface {
	ToGetUserLoyaltyPointsParams(*GetUserLoyaltyPointsParams) *sqlc.GetUserLoyaltyPointsParams
	ToUpdateUserLoyaltyPointsParams(*UpdateUserLoyaltyPointsParams) *sqlc.UpdateUserLoyaltyPointsParams
	ToCreatePointTransactionParams(*CreatePointTransactionParams) *sqlc.CreatePointTransactionParams
	ToListPointTransactionsParams(*ListPointTransactionsParams) *sqlc.ListPointTransactionsParams
	ToCountPointTransactionsParams(*CountPointTransactionsParams) *sqlc.CountPointTransactionsParams
	ToGetPointTransactionByReferenceParams(*GetPointTransactionByReferenceParams) *sqlc.GetPointTransactionByReferenceParams

	ToCreatePointTransactionResult(*sqlc.CreatePointTransactionRow) *CreatePointTransactionResult
	ToListPointTransactionsResults([]*sqlc.ListPointTransactionsRow) []*ListPointTransactionsResult
	ToGetPointTransactionByReferenceResult(*sqlc.GetPointTransactionByReferenceRow) *GetPointTransactionByReferenceResult
}
