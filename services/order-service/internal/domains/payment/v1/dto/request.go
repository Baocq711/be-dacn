package dto

import (
	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type GetPaymentRequest struct {
	PaymentId      string `field:"paymentId" validate:"required,uuidv7" mod:"trim"`
	IncludeDeleted *bool  `field:"includeDeleted" validate:"omitempty"`
}

type GetPaymentByOrderIdRequest struct {
	OrderId        string `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	IncludeDeleted *bool  `field:"includeDeleted" validate:"omitempty"`
}

type ListPaymentsRequest struct {
	PaginationRequest *dto.PaginationRequest `field:"paginationRequest"`
	OrderBy           *string                `field:"orderBy" validate:"omitempty,oneof=created_at updated_at amount status" mod:"trim"`
	Status            *enum.PaymentStatus    `field:"status" validate:"omitempty,gt=0"`
	PaymentMethod     *enum.PaymentMethod    `field:"paymentMethod" validate:"omitempty,gt=0"`
	OrderId           *string                `field:"orderId" validate:"omitempty,uuidv7" mod:"trim"`
	IncludeDeleted    *bool                  `field:"includeDeleted" validate:"omitempty"`
}

type UpdatePaymentMethodRequest struct {
	OrderId       string             `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	PaymentMethod enum.PaymentMethod `field:"paymentMethod" validate:"required,gt=0"`
}

type UpdatePaymentStatusRequest struct {
	PaymentId string             `field:"paymentId" validate:"required,uuidv7" mod:"trim"`
	Status    enum.PaymentStatus `field:"status" validate:"required,gt=0"`
}

type RetryPaymentRequest struct {
	OrderId       string              `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	PaymentMethod *enum.PaymentMethod `field:"paymentMethod" validate:"omitempty,gt=0"`
}

type SoftDeletePaymentRequest struct {
	PaymentId string `field:"paymentId" validate:"required,uuidv7" mod:"trim"`
}

type RestorePaymentRequest struct {
	PaymentId string `field:"paymentId" validate:"required,uuidv7" mod:"trim"`
}

type CreatePaymentUrlRequest struct {
	OrderId   string `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	IpAddress string `field:"ipAddress" validate:"required,ip" mod:"trim"`
	Locale    string `field:"locale" validate:"omitempty,oneof=vn en" mod:"trim,lower"`
}

type VnpayIpnRequest struct {
	Params map[string]string `field:"params" validate:"required,min=1"`
}

type VnpayReturnRequest struct {
	Params map[string]string `field:"params" validate:"required,min=1"`
}

type RefundPaymentRequest struct {
	OrderId   string `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	IpAddress string `field:"ipAddress" validate:"required,ip" mod:"trim"`
	Reason    string `field:"reason" validate:"required,min=1,max=500" mod:"trim"`
	Amount    *int64 `field:"amount" validate:"omitempty,gt=0"`
}
