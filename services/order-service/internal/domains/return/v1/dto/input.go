package dto

import (
	returnEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/return/v1/enum"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/google/uuid"
)

type CreateReturnRequestItemInput struct {
	OrderItemId   uuid.UUID
	Quantity      int64
	ItemCondition returnEnumV1.ReturnItemCondition
}

type CreateReturnRequestInput struct {
	OrderId      uuid.UUID
	ReasonCode   returnEnumV1.ReturnReasonCode
	ReasonText   *string
	Photos       []string
	RefundMethod returnEnumV1.RefundMethod
	Items        []*CreateReturnRequestItemInput
}

type GetReturnRequestByIdInput struct {
	ReturnRequestId uuid.UUID
}

type ListMyReturnRequestsInput struct {
	*grpcDto.PaginationRequest
	Status *returnEnumV1.ReturnStatus
}

type ListReturnRequestsForAdminInput struct {
	*grpcDto.PaginationRequest
	Status *returnEnumV1.ReturnStatus
}

type ApproveReturnRequestInput struct {
	ReturnRequestId uuid.UUID
	AdminNote       *string
}

type RejectReturnRequestInput struct {
	ReturnRequestId uuid.UUID
	AdminNote       *string
}

type ConfirmReturnReceivedInput struct {
	ReturnRequestId uuid.UUID
	AdminNote       *string
}

type ProcessRefundInput struct {
	ReturnRequestId uuid.UUID
	AdminNote       *string
}

type CancelReturnRequestInput struct {
	ReturnRequestId uuid.UUID
}
