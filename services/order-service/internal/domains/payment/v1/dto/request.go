package dto

import (
	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type GetPaymentRequest struct {
	PaymentId      string `field:"paymentId"`
	IncludeDeleted *bool  `field:"includeDeleted"`
}

type GetPaymentByOrderIdRequest struct {
	OrderId        string `field:"orderId"`
	IncludeDeleted *bool  `field:"includeDeleted"`
}

type ListPaymentsRequest struct {
	PaginationRequest *dto.PaginationRequest `field:"paginationRequest"`
	OrderBy           *string                `field:"orderBy"`
	Status            *enum.PaymentStatus    `field:"status"`
	PaymentMethod     *enum.PaymentMethod    `field:"paymentMethod"`
	OrderId           *string                `field:"orderId"`
	IncludeDeleted    *bool                  `field:"includeDeleted"`
}

type UpdatePaymentMethodRequest struct {
	OrderId       string             `field:"orderId"`
	PaymentMethod enum.PaymentMethod `field:"paymentMethod"`
}

type UpdatePaymentStatusRequest struct {
	PaymentId string             `field:"paymentId"`
	Status    enum.PaymentStatus `field:"status"`
}

type RetryPaymentRequest struct {
	OrderId       string              `field:"orderId"`
	PaymentMethod *enum.PaymentMethod `field:"paymentMethod"`
}

type SoftDeletePaymentRequest struct {
	PaymentId string `field:"paymentId"`
}

type RestorePaymentRequest struct {
	PaymentId string `field:"paymentId"`
}

type CreatePaymentURLRequest struct {
	OrderId   string `field:"orderId"`
	IpAddress string `field:"ipAddress"`
	Locale    string `field:"locale"`
}

type VNPayIPNRequest struct {
	Params map[string]string `field:"params"`
}

type VNPayReturnRequest struct {
	Params map[string]string `field:"params"`
}

type RefundPaymentRequest struct {
	OrderId   string `field:"orderId"`
	IpAddress string `field:"ipAddress"`
	Reason    string `field:"reason"`
	Amount    *int64 `field:"amount"`
}
