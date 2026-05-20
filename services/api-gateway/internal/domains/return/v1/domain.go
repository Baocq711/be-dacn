package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ReturnRequest struct {
	ReturnRequestId string
	OrderId         string
	UserId          string
	Status          string
	ReasonCode      string
	ReasonText      *string
	Photos          []string
	AdminNote       *string
	RefundMethod    string
	RefundAmount    int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type ReturnRequestItem struct {
	ReturnRequestItemId string
	ReturnRequestId     string
	OrderItemId         string
	Quantity            int64
	ItemCondition       string
	CreatedAt           time.Time
	ProductId           string
	VariantId           string
	ProductName         string
	Sku                 string
	ItemImages          []string
	FinalPrice          int64
	PurchasedQuantity   int64
}

type CreateReturnRequestItemInput struct {
	OrderItemId   string
	Quantity      int64
	ItemCondition string
}

type CreateReturnRequestInput struct {
	OrderId      string
	ReasonCode   string
	ReasonText   *string
	Photos       []string
	RefundMethod string
	Items        []*CreateReturnRequestItemInput
}

type CreateReturnRequestResult struct {
	ReturnRequest *ReturnRequest
	Items         []*ReturnRequestItem
}

type GetReturnRequestByIdInput struct {
	ReturnRequestId string
}

type GetReturnRequestByIdResult struct {
	ReturnRequest *ReturnRequest
	Items         []*ReturnRequestItem
}

type ListReturnRequestsInput struct {
	*dto.PaginationRequest
	Status *string
}

type ListReturnRequestsResult struct {
	ReturnRequests     []*ReturnRequest
	PaginationResponse *dto.PaginationResponse
}

type AdminActionInput struct {
	ReturnRequestId string
	AdminNote       *string
}

type CancelReturnInput struct {
	ReturnRequestId string
}
