package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type CreateReturnItemBody struct {
	OrderItemId   string `json:"orderItemId" validate:"required,uuidv7"`
	Quantity      int64  `json:"quantity" validate:"required,gte=1"`
	ItemCondition string `json:"itemCondition" validate:"required,oneof=new used damaged"`
}

type CreateReturnRequestBody struct {
	OrderId      string                  `json:"orderId" validate:"required,uuidv7"`
	ReasonCode   string                  `json:"reasonCode" validate:"required,oneof=wrong_size wrong_item defective not_as_described damaged_in_transit changed_mind other"`
	ReasonText   *string                 `json:"reasonText,omitempty" validate:"omitempty,min=1,max=2000"`
	Photos       []string                `json:"photos,omitempty" validate:"omitempty,dive,url"`
	RefundMethod string                  `json:"refundMethod" validate:"required,oneof=original loyalty"`
	Items        []*CreateReturnItemBody `json:"items" validate:"required,min=1,dive"`
}

type CreateReturnRequestRequest struct {
	Body CreateReturnRequestBody
}

type GetReturnUri struct {
	ReturnRequestId string `uri:"returnRequestId" validate:"required,uuidv7"`
}

type GetReturnRequest struct {
	Uri GetReturnUri
}

type ListReturnsQuery struct {
	*dto.PaginationRequest
	Status *string `form:"status" validate:"omitempty,oneof=pending_approval approved rejected received refunded cancelled"`
}

type ListReturnsRequest struct {
	Query ListReturnsQuery
}

type AdminActionBody struct {
	AdminNote *string `json:"adminNote,omitempty" validate:"omitempty,min=1,max=2000"`
}

type AdminActionRequest struct {
	Uri  GetReturnUri
	Body AdminActionBody
}

type CancelReturnRequest struct {
	Uri GetReturnUri
}
