package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ReturnRequestResponse struct {
	ReturnRequestId string    `json:"returnRequestId"`
	OrderId         string    `json:"orderId"`
	UserId          string    `json:"userId"`
	Status          string    `json:"status"`
	ReasonCode      string    `json:"reasonCode"`
	ReasonText      *string   `json:"reasonText,omitempty"`
	Photos          []string  `json:"photos"`
	AdminNote       *string   `json:"adminNote,omitempty"`
	RefundMethod    string    `json:"refundMethod"`
	RefundAmount    int64     `json:"refundAmount"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type ReturnRequestItemResponse struct {
	ReturnRequestItemId string    `json:"returnRequestItemId"`
	ReturnRequestId     string    `json:"returnRequestId"`
	OrderItemId         string    `json:"orderItemId"`
	Quantity            int64     `json:"quantity"`
	ItemCondition       string    `json:"itemCondition"`
	CreatedAt           time.Time `json:"createdAt"`
	ProductId           string    `json:"productId"`
	VariantId           string    `json:"variantId"`
	ProductName         string    `json:"productName"`
	Sku                 string    `json:"sku"`
	ItemImages          []string  `json:"itemImages"`
	FinalPrice          int64     `json:"finalPrice"`
	PurchasedQuantity   int64     `json:"purchasedQuantity"`
}

type ReturnRequestWithItemsResponse struct {
	ReturnRequest *ReturnRequestResponse       `json:"returnRequest"`
	Items         []*ReturnRequestItemResponse `json:"items"`
}

type ListReturnsResponse struct {
	ReturnRequests     []*ReturnRequestResponse `json:"returnRequests"`
	PaginationResponse *dto.PaginationResponse  `json:"pagination"`
}
