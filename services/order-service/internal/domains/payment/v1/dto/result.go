package dto

import (
	"time"

	paymentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	"github.com/google/uuid"
)

type CreatePaymentResult struct {
	PaymentId         uuid.UUID
	OrderId           uuid.UUID
	PaymentMethod     paymentEnumV1.PaymentMethod
	Status            paymentEnumV1.PaymentStatus
	Amount            int64
	PaidAt            *time.Time
	TransactionNo     *string
	BankCode          *string
	CardType          *string
	TxnRef            *string
	VnpayResponseCode *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

type GetPaymentByIdResult struct {
	PaymentId         uuid.UUID
	OrderId           uuid.UUID
	PaymentMethod     paymentEnumV1.PaymentMethod
	Status            paymentEnumV1.PaymentStatus
	Amount            int64
	PaidAt            *time.Time
	TransactionNo     *string
	BankCode          *string
	CardType          *string
	TxnRef            *string
	VnpayResponseCode *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

type GetPaymentByOrderIdResult struct {
	PaymentId         uuid.UUID
	OrderId           uuid.UUID
	PaymentMethod     paymentEnumV1.PaymentMethod
	Status            paymentEnumV1.PaymentStatus
	Amount            int64
	PaidAt            *time.Time
	TransactionNo     *string
	BankCode          *string
	CardType          *string
	TxnRef            *string
	VnpayResponseCode *string
	VnpayPayDate      *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

type ListPaymentsResult struct {
	PaymentId         uuid.UUID
	OrderId           uuid.UUID
	PaymentMethod     paymentEnumV1.PaymentMethod
	Status            paymentEnumV1.PaymentStatus
	Amount            int64
	PaidAt            *time.Time
	TransactionNo     *string
	BankCode          *string
	CardType          *string
	TxnRef            *string
	VnpayResponseCode *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

type RestorePaymentByIdResult struct {
	PaymentId         uuid.UUID
	OrderId           uuid.UUID
	PaymentMethod     paymentEnumV1.PaymentMethod
	Status            paymentEnumV1.PaymentStatus
	Amount            int64
	PaidAt            *time.Time
	TransactionNo     *string
	BankCode          *string
	CardType          *string
	TxnRef            *string
	VnpayResponseCode *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

type SoftDeletePaymentByIdResult struct {
	PaymentId         uuid.UUID
	OrderId           uuid.UUID
	PaymentMethod     paymentEnumV1.PaymentMethod
	Status            paymentEnumV1.PaymentStatus
	Amount            int64
	PaidAt            *time.Time
	TransactionNo     *string
	BankCode          *string
	CardType          *string
	TxnRef            *string
	VnpayResponseCode *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

type UpdatePaymentMethodByOrderIdResult struct {
	PaymentId         uuid.UUID
	OrderId           uuid.UUID
	PaymentMethod     paymentEnumV1.PaymentMethod
	Status            paymentEnumV1.PaymentStatus
	Amount            int64
	PaidAt            *time.Time
	TransactionNo     *string
	BankCode          *string
	CardType          *string
	TxnRef            *string
	VnpayResponseCode *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

type UpdatePaymentStatusByIdResult struct {
	PaymentId         uuid.UUID
	OrderId           uuid.UUID
	PaymentMethod     paymentEnumV1.PaymentMethod
	Status            paymentEnumV1.PaymentStatus
	Amount            int64
	PaidAt            *time.Time
	TransactionNo     *string
	BankCode          *string
	CardType          *string
	TxnRef            *string
	VnpayResponseCode *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

type UpdatePaymentVnpayFieldsByOrderIdResult struct {
	PaymentId              uuid.UUID
	OrderId                uuid.UUID
	PaymentMethod          paymentEnumV1.PaymentMethod
	Status                 paymentEnumV1.PaymentStatus
	Amount                 int64
	PaidAt                 *time.Time
	TransactionNo          *string
	BankCode               *string
	CardType               *string
	TxnRef                 *string
	VnpayResponseCode      *string
	VnpayPayDate           *string
	VnpayTransactionStatus *string
	CreatedAt              time.Time
	UpdatedAt              time.Time
	DeletedAt              *time.Time
}

type GetPaymentByTxnRefResult struct {
	PaymentId         uuid.UUID
	OrderId           uuid.UUID
	PaymentMethod     paymentEnumV1.PaymentMethod
	Status            paymentEnumV1.PaymentStatus
	Amount            int64
	PaidAt            *time.Time
	TransactionNo     *string
	BankCode          *string
	CardType          *string
	TxnRef            *string
	VnpayResponseCode *string
	VnpayPayDate      *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

type SetPaymentTxnRefAndExpiryResult struct {
	PaymentId         uuid.UUID
	OrderId           uuid.UUID
	PaymentMethod     paymentEnumV1.PaymentMethod
	Status            paymentEnumV1.PaymentStatus
	Amount            int64
	PaidAt            *time.Time
	TransactionNo     *string
	BankCode          *string
	CardType          *string
	TxnRef            *string
	VnpayResponseCode *string
	UrlExpiresAt      *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}
