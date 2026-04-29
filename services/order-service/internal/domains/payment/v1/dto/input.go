package dto

import (
	paymentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	uuid "github.com/google/uuid"
)

type GetPaymentInput struct {
	PaymentId      uuid.UUID
	IncludeDeleted *bool
}

type GetPaymentByOrderIdInput struct {
	OrderId        uuid.UUID
	IncludeDeleted *bool
}

type ListPaymentsInput struct {
	PaginationRequest *dto.PaginationRequest
	OrderBy           *string
	Status            *paymentEnumV1.PaymentStatus
	PaymentMethod     *paymentEnumV1.PaymentMethod
	OrderId           *uuid.UUID
	IncludeDeleted    *bool
}

type UpdatePaymentMethodInput struct {
	OrderId       uuid.UUID
	PaymentMethod paymentEnumV1.PaymentMethod
}

type UpdatePaymentStatusInput struct {
	PaymentId uuid.UUID
	Status    paymentEnumV1.PaymentStatus
}

type RetryPaymentInput struct {
	OrderId       uuid.UUID
	PaymentMethod *paymentEnumV1.PaymentMethod
}

type SoftDeletePaymentInput struct {
	PaymentId uuid.UUID
}

type RestorePaymentInput struct {
	PaymentId uuid.UUID
}

type CreatePaymentURLInput struct {
	OrderId   uuid.UUID
	IpAddress string
	Locale    string
}

type VNPayIPNInput struct {
	Params map[string]string
}

type VNPayReturnInput struct {
	Params map[string]string
}

type RefundPaymentInput struct {
	OrderId   uuid.UUID
	IpAddress string
	Reason    string
	Amount    *int64
}
