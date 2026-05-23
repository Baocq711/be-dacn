package v1

import orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/return/v1:StatusProtoToString
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/return/v1:ReasonCodeProtoToString
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/return/v1:RefundMethodProtoToString
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/return/v1:ItemConditionProtoToString
type HandlerMapper interface {
	// goverter:autoMap Body
	ToCreateReturnRequestInput(*CreateReturnRequestRequest) *CreateReturnRequestInput
	// goverter:autoMap Uri
	ToGetReturnRequestByIdInput(*GetReturnRequest) *GetReturnRequestByIdInput
	// goverter:autoMap Query
	ToListReturnRequestsInput(*ListReturnsRequest) *ListReturnRequestsInput
	// goverter:autoMap Uri
	ToCancelReturnInput(*CancelReturnRequest) *CancelReturnInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToAdminActionInput(*AdminActionRequest) *AdminActionInput

	ToReturnRequestWithItemsResponseFromCreate(*CreateReturnRequestResult) *ReturnRequestWithItemsResponse
	ToReturnRequestWithItemsResponseFromGet(*GetReturnRequestByIdResult) *ReturnRequestWithItemsResponse
	ToListReturnsResponse(*ListReturnRequestsResult) *ListReturnsResponse

	toCreateReturnRequestItemInput(*CreateReturnItemBody) *CreateReturnRequestItemInput
	toReturnRequestResponse(*ReturnRequest) *ReturnRequestResponse
	toReturnRequestItemResponse(*ReturnRequestItem) *ReturnRequestItemResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/return/v1:StatusStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/return/v1:StatusProtoToString
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/return/v1:ReasonCodeStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/return/v1:ReasonCodeProtoToString
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/return/v1:RefundMethodStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/return/v1:RefundMethodProtoToString
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/return/v1:ItemConditionStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/return/v1:ItemConditionProtoToString
type ClientMapper interface {
	ToCreateReturnRequestProto(*CreateReturnRequestInput) *orderv1.CreateReturnRequestRequest
	ToGetReturnRequestByIdProto(*GetReturnRequestByIdInput) *orderv1.GetReturnRequestByIdRequest
	ToListMyReturnRequestsProto(*ListReturnRequestsInput) *orderv1.ListMyReturnRequestsRequest
	ToListReturnRequestsForAdminProto(*ListReturnRequestsInput) *orderv1.ListReturnRequestsForAdminRequest
	ToCancelReturnRequestProto(*CancelReturnInput) *orderv1.CancelReturnRequestRequest
	ToApproveReturnRequestProto(*AdminActionInput) *orderv1.ApproveReturnRequestRequest
	ToRejectReturnRequestProto(*AdminActionInput) *orderv1.RejectReturnRequestRequest
	ToConfirmReturnReceivedProto(*AdminActionInput) *orderv1.ConfirmReturnReceivedRequest
	ToProcessRefundProto(*AdminActionInput) *orderv1.ProcessRefundRequest

	ToCreateReturnRequestResult(*orderv1.CreateReturnRequestResponse) *CreateReturnRequestResult
	ToGetReturnRequestByIdResult(*orderv1.GetReturnRequestByIdResponse) *GetReturnRequestByIdResult
	ToListReturnRequestsResultFromMy(*orderv1.ListMyReturnRequestsResponse) *ListReturnRequestsResult
	ToListReturnRequestsResultFromAdmin(*orderv1.ListReturnRequestsForAdminResponse) *ListReturnRequestsResult

	toCreateReturnRequestItemProto(*CreateReturnRequestItemInput) *orderv1.CreateReturnRequestRequest_Item
	toReturnRequest(*orderv1.ReturnRequest) *ReturnRequest
	toReturnRequestItem(*orderv1.ReturnRequestItem) *ReturnRequestItem
}
