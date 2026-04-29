package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"

	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type GetPaymentResponse struct {
	Payment *PaymentResponse
}

type GetPaymentByOrderIdResponse struct {
	Payment *PaymentResponse
}

type ListPaymentsResponse struct {
	PaginationResponse *dto.PaginationResponse
	Payments           []*PaymentResponse
}

type UpdatePaymentMethodResponse struct {
	Payment *PaymentResponse
}

type UpdatePaymentStatusResponse struct {
	Payment *PaymentResponse
}

type RetryPaymentResponse struct {
	Payment *PaymentResponse
}

type SoftDeletePaymentResponse struct {
	Payment *PaymentResponse
}

type RestorePaymentResponse struct {
	Payment *PaymentResponse
}

type CreatePaymentURLResponse struct {
	PaymentUrl string
}

type VNPayIPNResponse struct {
	RspCode string
	Message string
}

type VNPayReturnResponse struct {
	Status  string
	OrderId string
	Amount  int64
	Message string
}

type RefundPaymentResponse struct {
	Payment *PaymentResponse
}

type PaymentResponse struct {
	PaymentId         string
	OrderId           string
	PaymentMethod     enum.PaymentMethod
	Status            enum.PaymentStatus
	Amount            int64
	PaidAt            *time.Time
	CreatedAt         *time.Time
	UpdatedAt         *time.Time
	TransactionNo     *string
	BankCode          *string
	CardType          *string
	TxnRef            *string
	VnpayResponseCode *string
	DeletedAt         *time.Time
}
