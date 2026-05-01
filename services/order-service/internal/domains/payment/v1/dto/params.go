package dto

import (
	"time"

	paymentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	"github.com/google/uuid"
)

type CountPaymentsParams struct {
	IncludeDeleted bool
	OrderId        *uuid.UUID
	Status         *paymentEnumV1.PaymentStatus
	PaymentMethod  *paymentEnumV1.PaymentMethod
}

type CreatePaymentParams struct {
	OrderId uuid.UUID
	Method  paymentEnumV1.PaymentMethod
	Status  paymentEnumV1.PaymentStatus
	Amount  int64
}

type GetPaymentByIdParams struct {
	PaymentId      uuid.UUID
	IncludeDeleted bool
}

type GetPaymentByOrderIdParams struct {
	OrderId        uuid.UUID
	IncludeDeleted bool
}

type ListPaymentsParams struct {
	IncludeDeleted bool
	OrderId        *uuid.UUID
	Status         *paymentEnumV1.PaymentStatus
	PaymentMethod  *paymentEnumV1.PaymentMethod
	OrderBy        string
	Order          string
	Offset         int64
	Limit          int64
}

type RestorePaymentByIdParams struct {
	PaymentId uuid.UUID
}

type SoftDeletePaymentByIdParams struct {
	PaymentId uuid.UUID
}

type UpdatePaymentMethodByOrderIdParams struct {
	PaymentMethod paymentEnumV1.PaymentMethod
	OrderId       uuid.UUID
}

type UpdatePaymentStatusByIdParams struct {
	Status    paymentEnumV1.PaymentStatus
	PaymentId uuid.UUID
}

type UpdatePaymentVnpayFieldsByOrderIdParams struct {
	TransactionNo          *string
	BankCode               *string
	CardType               *string
	TxnRef                 *string
	VnpayResponseCode      *string
	Status                 *paymentEnumV1.PaymentStatus
	VnpayPayDate           *string
	VnpayTransactionStatus *string
	OrderId                uuid.UUID
}

type GetPaymentByTxnRefParams struct {
	TxnRef string
}

type SetPaymentTxnRefAndExpiryParams struct {
	OrderId      uuid.UUID
	TxnRef       string
	UrlExpiresAt time.Time
}
