package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type GetPaymentInput struct {
	PaymentId      string
	IncludeDeleted *bool
}

type GetPaymentByOrderIdInput struct {
	OrderId        string
	IncludeDeleted *bool
}

type ListPaymentsInput struct {
	*dto.PaginationRequest
	OrderBy        *string
	Status         *enum.PaymentStatus
	PaymentMethod  *enum.PaymentMethod
	OrderId        *string
	IncludeDeleted *bool
}

type UpdatePaymentMethodInput struct {
	OrderId       string
	PaymentMethod enum.PaymentMethod
}

type UpdatePaymentStatusInput struct {
	PaymentId string
	Status    enum.PaymentStatus
}

type RetryPaymentInput struct {
	OrderId       string
	PaymentMethod *enum.PaymentMethod
}

type CreatePaymentUrlInput struct {
	OrderId   string
	IpAddress string
	Locale    string
}

type SoftDeletePaymentInput struct {
	PaymentId string
}

type RestorePaymentInput struct {
	PaymentId string
}

type RefundPaymentInput struct {
	OrderId   string
	IpAddress string
	Reason    string
	Amount    *int64
}

type GetPaymentResult struct {
	Payment *PaymentResult
}

type GetPaymentByOrderIdResult struct {
	Payment *PaymentResult
}

type ListPaymentsResult struct {
	PaginationResponse *dto.PaginationResponse
	Payments           []*PaymentResult
}

type UpdatePaymentMethodResult struct {
	Payment *PaymentResult
}

type UpdatePaymentStatusResult struct {
	Payment *PaymentResult
}

type RetryPaymentResult struct {
	Payment *PaymentResult
}

type CreatePaymentUrlResult struct {
	PaymentUrl string
}

type SoftDeletePaymentResult struct {
	Payment *PaymentResult
}

type RestorePaymentResult struct {
	Payment *PaymentResult
}

type RefundPaymentResult struct {
	Payment *PaymentResult
}

type VnpayIpnInput struct {
	Params map[string]string
}

type VnpayIpnResult struct {
	RspCode string
	Message string
}

type VnpayReturnInput struct {
	Params map[string]string
}

type VnpayReturnResult struct {
	Status  string
	OrderId string
	Amount  int64
	Message string
}

type PaymentResult struct {
	PaymentId              string
	OrderId                string
	PaymentMethod          enum.PaymentMethod
	Status                 enum.PaymentStatus
	Amount                 int64
	PaidAt                 *time.Time
	CreatedAt              *time.Time
	UpdatedAt              *time.Time
	TransactionNo          *string
	BankCode               *string
	CardType               *string
	TxnRef                 *string
	VnpayResponseCode      *string
	VnpayPayDate           *string
	VnpayTransactionStatus *string
	UrlExpiresAt           *time.Time
	DeletedAt              *time.Time
}
