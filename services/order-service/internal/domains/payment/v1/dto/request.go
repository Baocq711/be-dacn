package dto

import (
	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type GetPaymentRequest struct {
	PaymentId      string
	IncludeDeleted *bool
}

type GetPaymentByOrderIdRequest struct {
	OrderId        string
	IncludeDeleted *bool
}

type ListPaymentsRequest struct {
	PaginationRequest *dto.PaginationRequest
	OrderBy           *string
	Status            *enum.PaymentStatus
	PaymentMethod     *enum.PaymentMethod
	OrderId           *string
	IncludeDeleted    *bool
}

type UpdatePaymentMethodRequest struct {
	OrderId       string
	PaymentMethod enum.PaymentMethod
}

type UpdatePaymentStatusRequest struct {
	PaymentId string
	Status    enum.PaymentStatus
}

type RetryPaymentRequest struct {
	OrderId       string
	PaymentMethod *enum.PaymentMethod
}

type SoftDeletePaymentRequest struct {
	PaymentId string
}

type RestorePaymentRequest struct {
	PaymentId string
}

type CreatePaymentURLRequest struct {
	OrderId   string
	IpAddress string
	Locale    string
}

type VNPayIPNRequest struct {
	Params map[string]string
}

type VNPayReturnRequest struct {
	Params map[string]string
}

type RefundPaymentRequest struct {
	OrderId   string
	IpAddress string
	Reason    string
	Amount    *int64
}
