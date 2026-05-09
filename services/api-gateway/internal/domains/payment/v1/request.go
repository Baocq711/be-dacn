package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type PaymentIdUri struct {
	PaymentId string `uri:"paymentId" validate:"required,uuidv7" mod:"trim"`
}

type OrderIdUri struct {
	OrderId string `uri:"orderId" validate:"required,uuidv7" mod:"trim"`
}

type IncludeDeletedQuery struct {
	IncludeDeleted *bool `form:"includeDeleted" validate:"omitempty"`
}

type GetPaymentRequest struct {
	Uri   PaymentIdUri
	Query IncludeDeletedQuery
}

type GetPaymentByOrderIdRequest struct {
	Uri   OrderIdUri
	Query IncludeDeletedQuery
}

type ListPaymentsQuery struct {
	*dto.PaginationRequest
	OrderBy        *string `form:"orderBy" validate:"omitempty,oneof=createdAt updatedAt amount status" mod:"trim"`
	Status         *string `form:"status" validate:"omitempty,oneof=pending paid failed refunded" mod:"trim,lcase"`
	PaymentMethod  *string `form:"paymentMethod" validate:"omitempty,oneof=cod bank_transfer credit_card e_wallet vnpay" mod:"trim,lcase"`
	OrderId        *string `form:"orderId" validate:"omitempty,uuidv7" mod:"trim"`
	IncludeDeleted *bool   `form:"includeDeleted" validate:"omitempty"`
}

type ListPaymentsRequest struct {
	Query ListPaymentsQuery
}

type UpdatePaymentMethodBody struct {
	PaymentMethod string `json:"paymentMethod" validate:"required,oneof=cod bank_transfer credit_card e_wallet vnpay" mod:"trim,lcase"`
}

type UpdatePaymentMethodRequest struct {
	Uri  OrderIdUri
	Body UpdatePaymentMethodBody
}

type UpdatePaymentStatusBody struct {
	Status string `json:"status" validate:"required,oneof=pending paid failed refunded" mod:"trim,lcase"`
}

type UpdatePaymentStatusRequest struct {
	Uri  PaymentIdUri
	Body UpdatePaymentStatusBody
}

type RetryPaymentBody struct {
	PaymentMethod *string `json:"paymentMethod,omitempty" validate:"omitempty,oneof=cod bank_transfer credit_card e_wallet vnpay" mod:"trim,lcase"`
}

type RetryPaymentRequest struct {
	Uri  OrderIdUri
	Body RetryPaymentBody
}

type CreatePaymentUrlBody struct {
	Locale    string `json:"locale" validate:"required,oneof=vn en" mod:"trim,lcase"`
	ReturnUrl string `json:"returnUrl,omitempty" validate:"omitempty,url" mod:"trim"`
}

type CreatePaymentUrlRequest struct {
	Uri  OrderIdUri
	Body CreatePaymentUrlBody
}

type SoftDeletePaymentRequest struct {
	Uri PaymentIdUri
}

type RestorePaymentRequest struct {
	Uri PaymentIdUri
}

type RefundPaymentBody struct {
	Reason string `json:"reason" validate:"required,min=1,max=1000" mod:"trim"`
	Amount *int64 `json:"amount,omitempty" validate:"omitempty,gt=0"`
}

type RefundPaymentRequest struct {
	Uri  OrderIdUri
	Body RefundPaymentBody
}

type VnpayReturnQuery struct {
	Amount            int64  `form:"vnp_Amount,required" validate:"required,min=0"`
	BankCode          string `form:"vnp_BankCode,required" validate:"required"`
	BankTranNo        string `form:"vnp_BankTranNo,required" validate:"required"`
	CardType          string `form:"vnp_CardType,required" validate:"required"`
	OrderInfo         string `form:"vnp_OrderInfo,required" validate:"required"`
	PayDate           string `form:"vnp_PayDate,required" validate:"required" mod:"time=20060102150405"`
	ResponseCode      int64  `form:"vnp_ResponseCode,required" validate:"gte=0"`
	SecureHash        string `form:"vnp_SecureHash,required" validate:"required"`
	TmnCode           string `form:"vnp_TmnCode,required" validate:"required"`
	TransactionNo     int64  `form:"vnp_TransactionNo,required" validate:"required"`
	TransactionStatus int64  `form:"vnp_TransactionStatus,required" validate:"gte=0"`
	TxnRef            string `form:"vnp_TxnRef,required" validate:"required,uuidv7" mod:"uuid"`
}

type VnpayReturnRequest struct {
	Query VnpayReturnQuery
}

type VnpayIpnQuery struct {
	Amount            int64  `form:"vnp_Amount,required" validate:"required,min=0"`
	BankCode          string `form:"vnp_BankCode,required" validate:"required"`
	BankTranNo        string `form:"vnp_BankTranNo,required" validate:"required"`
	CardType          string `form:"vnp_CardType,required" validate:"required"`
	OrderInfo         string `form:"vnp_OrderInfo,required" validate:"required"`
	PayDate           string `form:"vnp_PayDate,required" validate:"required" mod:"time=20060102150405"`
	ResponseCode      int64  `form:"vnp_ResponseCode,required" validate:"gte=0"`
	SecureHash        string `form:"vnp_SecureHash,required" validate:"required"`
	TmnCode           string `form:"vnp_TmnCode,required" validate:"required"`
	TransactionNo     int64  `form:"vnp_TransactionNo,required" validate:"required"`
	TransactionStatus int64  `form:"vnp_TransactionStatus,required" validate:"gte=0"`
	TxnRef            string `form:"vnp_TxnRef,required" validate:"required,uuidv7" mod:"uuid"`
}

type VnpayIpnRequest struct {
	Query VnpayIpnQuery
}
