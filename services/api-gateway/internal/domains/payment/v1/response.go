package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type PaymentResponse struct {
	PaymentId         string     `json:"paymentId"`
	OrderId           string     `json:"orderId"`
	PaymentMethod     string     `json:"paymentMethod"`
	Status            string     `json:"status"`
	Amount            int64      `json:"amount"`
	PaidAt            *time.Time `json:"paidAt,omitempty"`
	CreatedAt         *time.Time `json:"createdAt,omitempty"`
	UpdatedAt         *time.Time `json:"updatedAt,omitempty"`
	TransactionNo     *string    `json:"transactionNo,omitempty"`
	BankCode          *string    `json:"bankCode,omitempty"`
	CardType          *string    `json:"cardType,omitempty"`
	TxnRef            *string    `json:"txnRef,omitempty"`
	VnpayResponseCode *string    `json:"vnpayResponseCode,omitempty"`
	DeletedAt         *time.Time `json:"deletedAt,omitempty"`
}

type GetPaymentResponse struct {
	Payment *PaymentResponse `json:"payment"`
}
type GetPaymentByOrderIdResponse struct {
	Payment *PaymentResponse `json:"payment"`
}
type ListPaymentsResponse struct {
	PaginationResponse *dto.PaginationResponse `json:"pagination"`
	Payments           []*PaymentResponse      `json:"payments"`
}
type UpdatePaymentMethodResponse struct {
	Payment *PaymentResponse `json:"payment"`
}
type UpdatePaymentStatusResponse struct {
	Payment *PaymentResponse `json:"payment"`
}
type RetryPaymentResponse struct {
	Payment *PaymentResponse `json:"payment"`
}
type CreatePaymentURLResponse struct {
	PaymentUrl string `json:"paymentUrl"`
}
type SoftDeletePaymentResponse struct {
	Payment *PaymentResponse `json:"payment"`
}
type RestorePaymentResponse struct {
	Payment *PaymentResponse `json:"payment"`
}
type RefundPaymentResponse struct {
	Payment *PaymentResponse `json:"payment"`
}
