package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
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
	*grpcDto.PaginationRequest `field:"paginationRequest"`
	OrderBy                    *string             `field:"orderBy" validate:"omitempty,oneof=createdAt updatedAt" mod:"trim"`
	Status                     *enum.PaymentStatus `field:"status" validate:"omitempty"`
	PaymentMethod              *enum.PaymentMethod `field:"paymentMethod" validate:"omitempty"`
	OrderId                    *string             `field:"orderId" validate:"omitempty,uuidv7" mod:"trim"`
	IncludeDeleted             *bool               `field:"includeDeleted" validate:"omitempty"`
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
	PaymentMethod *enum.PaymentMethod `field:"paymentMethod" validate:"omitempty"`
}

type SoftDeletePaymentRequest struct {
	PaymentId string `field:"paymentId" validate:"required,uuidv7" mod:"trim"`
}

type RestorePaymentRequest struct {
	PaymentId string `field:"paymentId" validate:"required,uuidv7" mod:"trim"`
}

type CreatePaymentUrlRequest struct {
	OrderId   string `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	IpAddress string `field:"ipAddress" validate:"required" mod:"trim"`
	Locale    string `field:"locale" validate:"omitempty,oneof=vn en" mod:"trim"`
}

type RefundPaymentRequest struct {
	OrderId   string `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	IpAddress string `field:"ipAddress" validate:"required" mod:"trim"`
	Reason    string `field:"reason" validate:"required,min=1,max=500" mod:"trim"`
	Amount    *int64 `field:"amount" validate:"omitempty,gt=0"`
}

type VnpayIpnRequest struct {
	Amount            int64     `field:"amount,required" validate:"required,min=0"`
	BankCode          string    `field:"bankCode,required" validate:"required"`
	BankTranNo        string    `field:"bankTranNo,required" validate:"required"`
	CardType          string    `field:"cardType,required" validate:"required"`
	OrderInfo         string    `field:"orderInfo,required" validate:"required"`
	PayDate           time.Time `field:"payDate,required" validate:"required"`
	ResponseCode      int64     `field:"responseCode,required" validate:"gte=0"`
	SecureHash        string    `field:"secureHash,required" validate:"required"`
	TmnCode           string    `field:"tmnCode,required" validate:"required"`
	TransactionNo     int64     `field:"transactionNo,required" validate:"required"`
	TransactionStatus int64     `field:"transactionStatus,required" validate:"gte=0"`
	TxnRef            string    `field:"txnRef,required" validate:"required,uuidv7" mod:"uuid"`
}

type VnpayReturnRequest struct {
	Amount            int64     `field:"amount,required" validate:"required,min=0"`
	BankCode          string    `field:"bankCode,required" validate:"required"`
	BankTranNo        string    `field:"bankTranNo,required" validate:"required"`
	CardType          string    `field:"cardType,required" validate:"required"`
	OrderInfo         string    `field:"orderInfo,required" validate:"required"`
	PayDate           time.Time `field:"payDate,required" validate:"required"`
	ResponseCode      int64     `field:"responseCode,required" validate:"gte=0"`
	SecureHash        string    `field:"secureHash,required" validate:"required"`
	TmnCode           string    `field:"tmnCode,required" validate:"required"`
	TransactionNo     int64     `field:"transactionNo,required" validate:"required"`
	TransactionStatus int64     `field:"transactionStatus,required" validate:"gte=0"`
	TxnRef            string    `field:"txnRef,required" validate:"required,uuidv7" mod:"uuid"`
}
