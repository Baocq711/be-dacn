package dto

import (
	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
)

func EnumToProtoPaymentMethod(pm enum.PaymentMethod) orderv1.PaymentMethod {
	switch pm {
	case enum.PaymentMethod_COD:
		return orderv1.PaymentMethod_PAYMENT_METHOD_COD
	case enum.PaymentMethod_BANK_TRANSFER:
		return orderv1.PaymentMethod_PAYMENT_METHOD_BANK_TRANSFER
	case enum.PaymentMethod_CREDIT_CARD:
		return orderv1.PaymentMethod_PAYMENT_METHOD_CREDIT_CARD
	case enum.PaymentMethod_E_WALLET:
		return orderv1.PaymentMethod_PAYMENT_METHOD_E_WALLET
	case enum.PaymentMethod_VNPAY:
		return orderv1.PaymentMethod_PAYMENT_METHOD_VNPAY
	default:
		return orderv1.PaymentMethod_PAYMENT_METHOD_UNSPECIFIED
	}
}

func ProtoToEnumPaymentMethod(pm orderv1.PaymentMethod) enum.PaymentMethod {
	switch pm {
	case orderv1.PaymentMethod_PAYMENT_METHOD_COD:
		return enum.PaymentMethod_COD
	case orderv1.PaymentMethod_PAYMENT_METHOD_BANK_TRANSFER:
		return enum.PaymentMethod_BANK_TRANSFER
	case orderv1.PaymentMethod_PAYMENT_METHOD_CREDIT_CARD:
		return enum.PaymentMethod_CREDIT_CARD
	case orderv1.PaymentMethod_PAYMENT_METHOD_E_WALLET:
		return enum.PaymentMethod_E_WALLET
	case orderv1.PaymentMethod_PAYMENT_METHOD_VNPAY:
		return enum.PaymentMethod_VNPAY
	default:
		return enum.PaymentMethod_UNSPECIFIED
	}
}

func EnumToProtoPaymentStatus(ps enum.PaymentStatus) orderv1.PaymentStatus {
	switch ps {
	case enum.PaymentStatus_PENDING:
		return orderv1.PaymentStatus_PAYMENT_STATUS_PENDING
	case enum.PaymentStatus_PAID:
		return orderv1.PaymentStatus_PAYMENT_STATUS_PAID
	case enum.PaymentStatus_FAILED:
		return orderv1.PaymentStatus_PAYMENT_STATUS_FAILED
	case enum.PaymentStatus_REFUNDED:
		return orderv1.PaymentStatus_PAYMENT_STATUS_REFUNDED
	default:
		return orderv1.PaymentStatus_PAYMENT_STATUS_UNSPECIFIED
	}
}

func ProtoToEnumPaymentStatus(ps orderv1.PaymentStatus) enum.PaymentStatus {
	switch ps {
	case orderv1.PaymentStatus_PAYMENT_STATUS_PENDING:
		return enum.PaymentStatus_PENDING
	case orderv1.PaymentStatus_PAYMENT_STATUS_PAID:
		return enum.PaymentStatus_PAID
	case orderv1.PaymentStatus_PAYMENT_STATUS_FAILED:
		return enum.PaymentStatus_FAILED
	case orderv1.PaymentStatus_PAYMENT_STATUS_REFUNDED:
		return enum.PaymentStatus_REFUNDED
	default:
		return enum.PaymentStatus_UNSPECIFIED
	}
}
