package dto

import (
	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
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
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
// goverter:extend EnumToProtoReturnStatus
// goverter:extend ProtoToEnumReturnStatus
// goverter:extend EnumToProtoReturnReasonCode
// goverter:extend ProtoToEnumReturnReasonCode
// goverter:extend EnumToProtoRefundMethod
// goverter:extend ProtoToEnumRefundMethod
// goverter:extend EnumToProtoReturnItemCondition
// goverter:extend ProtoToEnumReturnItemCondition
// goverter:extend PtrEnumToProtoReturnStatus
// goverter:extend PtrProtoToEnumReturnStatus
type HandlerMapper interface {
	ToCreateReturnRequestRequest(*orderv1.CreateReturnRequestRequest) *CreateReturnRequestRequest
	ToGetReturnRequestByIdRequest(*orderv1.GetReturnRequestByIdRequest) *GetReturnRequestByIdRequest
	ToListMyReturnRequestsRequest(*orderv1.ListMyReturnRequestsRequest) *ListMyReturnRequestsRequest
	ToListReturnRequestsForAdminRequest(*orderv1.ListReturnRequestsForAdminRequest) *ListReturnRequestsForAdminRequest
	ToApproveReturnRequestRequest(*orderv1.ApproveReturnRequestRequest) *ApproveReturnRequestRequest
	ToRejectReturnRequestRequest(*orderv1.RejectReturnRequestRequest) *RejectReturnRequestRequest
	ToConfirmReturnReceivedRequest(*orderv1.ConfirmReturnReceivedRequest) *ConfirmReturnReceivedRequest
	ToProcessRefundRequest(*orderv1.ProcessRefundRequest) *ProcessRefundRequest
	ToCancelReturnRequestRequest(*orderv1.CancelReturnRequestRequest) *CancelReturnRequestRequest

	ToCreateReturnRequestInput(*CreateReturnRequestRequest) *CreateReturnRequestInput
	ToGetReturnRequestByIdInput(*GetReturnRequestByIdRequest) *GetReturnRequestByIdInput
	ToListMyReturnRequestsInput(*ListMyReturnRequestsRequest) *ListMyReturnRequestsInput
	ToListReturnRequestsForAdminInput(*ListReturnRequestsForAdminRequest) *ListReturnRequestsForAdminInput
	ToApproveReturnRequestInput(*ApproveReturnRequestRequest) *ApproveReturnRequestInput
	ToRejectReturnRequestInput(*RejectReturnRequestRequest) *RejectReturnRequestInput
	ToConfirmReturnReceivedInput(*ConfirmReturnReceivedRequest) *ConfirmReturnReceivedInput
	ToProcessRefundInput(*ProcessRefundRequest) *ProcessRefundInput
	ToCancelReturnRequestInput(*CancelReturnRequestRequest) *CancelReturnRequestInput

	ToCreateReturnRequestResponse(*CreateReturnRequestResponse) *orderv1.CreateReturnRequestResponse
	ToGetReturnRequestByIdResponse(*GetReturnRequestByIdResponse) *orderv1.GetReturnRequestByIdResponse
	ToListMyReturnRequestsResponse(*ListMyReturnRequestsResponse) *orderv1.ListMyReturnRequestsResponse
	ToListReturnRequestsForAdminResponse(*ListReturnRequestsForAdminResponse) *orderv1.ListReturnRequestsForAdminResponse

	returnRequestToProto(*ReturnRequest) *orderv1.ReturnRequest
	returnRequestItemToProto(*ReturnRequestItem) *orderv1.ReturnRequestItem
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
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type RepositoryMapper interface {
	ToCreateReturnRequestParams(*CreateReturnRequestParams) *sqlc.CreateReturnRequestParams
	ToCreateReturnRequestItemParams(*CreateReturnRequestItemParams) *sqlc.CreateReturnRequestItemParams
	ToGetReturnRequestByIdParams(*GetReturnRequestByIdParams) *sqlc.GetReturnRequestByIdParams
	ToListReturnRequestItemsParams(*ListReturnRequestItemsParams) *sqlc.ListReturnRequestItemsParams
	ToListReturnRequestsByUserParams(*ListReturnRequestsByUserParams) *sqlc.ListReturnRequestsByUserParams
	ToCountReturnRequestsByUserParams(*CountReturnRequestsByUserParams) *sqlc.CountReturnRequestsByUserParams
	ToListReturnRequestsForAdminParams(*ListReturnRequestsForAdminParams) *sqlc.ListReturnRequestsForAdminParams
	ToCountReturnRequestsForAdminParams(*CountReturnRequestsForAdminParams) *sqlc.CountReturnRequestsForAdminParams
	ToUpdateReturnRequestStatusParams(*UpdateReturnRequestStatusParams) *sqlc.UpdateReturnRequestStatusParams
	ToCheckReturnExistsForOrderParams(*CheckReturnExistsForOrderParams) *sqlc.CheckReturnExistsForOrderParams
	ToSumReturnedQuantityByOrderItemParams(*SumReturnedQuantityByOrderItemParams) *sqlc.SumReturnedQuantityByOrderItemParams

	ToCreateReturnRequestResult(*sqlc.CreateReturnRequestRow) *CreateReturnRequestResult
	ToCreateReturnRequestItemResult(*sqlc.CreateReturnRequestItemRow) *CreateReturnRequestItemResult
	ToGetReturnRequestByIdResult(*sqlc.GetReturnRequestByIdRow) *GetReturnRequestByIdResult
	ToListReturnRequestItemsResult([]*sqlc.ListReturnRequestItemsRow) []*ListReturnRequestItemsResult
	ToListReturnRequestsByUserResult([]*sqlc.ListReturnRequestsByUserRow) []*ListReturnRequestsByUserResult
	ToListReturnRequestsForAdminResult([]*sqlc.ListReturnRequestsForAdminRow) []*ListReturnRequestsForAdminResult
	ToUpdateReturnRequestStatusResult(*sqlc.UpdateReturnRequestStatusRow) *UpdateReturnRequestStatusResult
}
