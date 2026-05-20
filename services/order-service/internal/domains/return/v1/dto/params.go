package dto

import (
	returnEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/return/v1/enum"
	"github.com/google/uuid"
)

type CreateReturnRequestParams struct {
	ReturnRequestId *uuid.UUID
	OrderId         uuid.UUID
	UserId          uuid.UUID
	ReasonCode      returnEnumV1.ReturnReasonCode
	ReasonText      *string
	Photos          []string
	RefundMethod    returnEnumV1.RefundMethod
	RefundAmount    int64
}

type CreateReturnRequestItemParams struct {
	ReturnRequestItemId *uuid.UUID
	ReturnRequestId     uuid.UUID
	OrderItemId         uuid.UUID
	Quantity            int64
	ItemCondition       returnEnumV1.ReturnItemCondition
}

type GetReturnRequestByIdParams struct {
	ReturnRequestId uuid.UUID
}

type ListReturnRequestItemsParams struct {
	ReturnRequestId uuid.UUID
}

type ListReturnRequestsByUserParams struct {
	UserId uuid.UUID
	Status *returnEnumV1.ReturnStatus
	Offset int64
	Limit  int64
}

type CountReturnRequestsByUserParams struct {
	UserId uuid.UUID
	Status *returnEnumV1.ReturnStatus
}

type ListReturnRequestsForAdminParams struct {
	Status *returnEnumV1.ReturnStatus
	Offset int64
	Limit  int64
}

type CountReturnRequestsForAdminParams struct {
	Status *returnEnumV1.ReturnStatus
}

type UpdateReturnRequestStatusParams struct {
	ReturnRequestId uuid.UUID
	Status          returnEnumV1.ReturnStatus
	AdminNote       *string
}

type CheckReturnExistsForOrderParams struct {
	OrderId uuid.UUID
}

type SumReturnedQuantityByOrderItemParams struct {
	OrderItemId uuid.UUID
}
