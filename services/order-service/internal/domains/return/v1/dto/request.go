package dto

import (
	returnEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/return/v1/enum"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type CreateReturnRequestItemRequest struct {
	OrderItemId   string                          `field:"orderItemId" validate:"required,uuidv7" mod:"trim"`
	Quantity      int64                           `field:"quantity" validate:"required,gte=1"`
	ItemCondition returnEnumV1.ReturnItemCondition `field:"itemCondition" validate:"required"`
}

type CreateReturnRequestRequest struct {
	OrderId      string                            `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	ReasonCode   returnEnumV1.ReturnReasonCode    `field:"reasonCode" validate:"required"`
	ReasonText   *string                           `field:"reasonText" validate:"omitempty,min=1,max=2000" mod:"trim"`
	Photos       []string                          `field:"photos" validate:"omitempty,dive,url" mod:"dive,trim"`
	RefundMethod returnEnumV1.RefundMethod        `field:"refundMethod" validate:"required"`
	Items        []*CreateReturnRequestItemRequest `field:"items" validate:"required,min=1,dive"`
}

type GetReturnRequestByIdRequest struct {
	ReturnRequestId string `field:"returnRequestId" validate:"required,uuidv7" mod:"trim"`
}

type ListMyReturnRequestsRequest struct {
	*grpcDto.PaginationRequest `field:"pagination"`
	Status                     *returnEnumV1.ReturnStatus `field:"status" validate:"omitempty"`
}

type ListReturnRequestsForAdminRequest struct {
	*grpcDto.PaginationRequest `field:"pagination"`
	Status                     *returnEnumV1.ReturnStatus `field:"status" validate:"omitempty"`
}

type ApproveReturnRequestRequest struct {
	ReturnRequestId string  `field:"returnRequestId" validate:"required,uuidv7" mod:"trim"`
	AdminNote       *string `field:"adminNote" validate:"omitempty,min=1,max=2000" mod:"trim"`
}

type RejectReturnRequestRequest struct {
	ReturnRequestId string  `field:"returnRequestId" validate:"required,uuidv7" mod:"trim"`
	AdminNote       *string `field:"adminNote" validate:"omitempty,min=1,max=2000" mod:"trim"`
}

type ConfirmReturnReceivedRequest struct {
	ReturnRequestId string  `field:"returnRequestId" validate:"required,uuidv7" mod:"trim"`
	AdminNote       *string `field:"adminNote" validate:"omitempty,min=1,max=2000" mod:"trim"`
}

type ProcessRefundRequest struct {
	ReturnRequestId string  `field:"returnRequestId" validate:"required,uuidv7" mod:"trim"`
	AdminNote       *string `field:"adminNote" validate:"omitempty,min=1,max=2000" mod:"trim"`
}

type CancelReturnRequestRequest struct {
	ReturnRequestId string `field:"returnRequestId" validate:"required,uuidv7" mod:"trim"`
}
