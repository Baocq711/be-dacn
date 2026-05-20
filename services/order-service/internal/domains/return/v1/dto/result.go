package dto

import (
	"time"

	returnEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/return/v1/enum"
	"github.com/google/uuid"
)

type ReturnRequestRow struct {
	ReturnRequestId uuid.UUID
	OrderId         uuid.UUID
	UserId          uuid.UUID
	Status          returnEnumV1.ReturnStatus
	ReasonCode      returnEnumV1.ReturnReasonCode
	ReasonText      *string
	Photos          []string
	AdminNote       *string
	RefundMethod    returnEnumV1.RefundMethod
	RefundAmount    int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type CreateReturnRequestResult = ReturnRequestRow
type GetReturnRequestByIdResult = ReturnRequestRow
type ListReturnRequestsByUserResult = ReturnRequestRow
type ListReturnRequestsForAdminResult = ReturnRequestRow
type UpdateReturnRequestStatusResult = ReturnRequestRow

type CreateReturnRequestItemResult struct {
	ReturnRequestItemId uuid.UUID
	ReturnRequestId     uuid.UUID
	OrderItemId         uuid.UUID
	Quantity            int64
	ItemCondition       returnEnumV1.ReturnItemCondition
	CreatedAt           time.Time
}

type ListReturnRequestItemsResult struct {
	ReturnRequestItemId uuid.UUID
	ReturnRequestId     uuid.UUID
	OrderItemId         uuid.UUID
	Quantity            int64
	ItemCondition       returnEnumV1.ReturnItemCondition
	CreatedAt           time.Time
	ProductId           uuid.UUID
	VariantId           uuid.UUID
	ProductName         string
	Sku                 string
	ItemImages          []string
	FinalPrice          int64
	PurchasedQuantity   int64
}
