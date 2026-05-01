package dto

import (
	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
)

func EnumToProtoPaymentMethod(pm enum.PaymentMethod) orderv1.PaymentMethod {
	switch pm {
	case enum.PaymentMethodCOD:
		return orderv1.PaymentMethod_PAYMENT_METHOD_COD
	case enum.PaymentMethodBANK_TRANSFER:
		return orderv1.PaymentMethod_PAYMENT_METHOD_BANK_TRANSFER
	case enum.PaymentMethodCREDIT_CARD:
		return orderv1.PaymentMethod_PAYMENT_METHOD_CREDIT_CARD
	case enum.PaymentMethodE_WALLET:
		return orderv1.PaymentMethod_PAYMENT_METHOD_E_WALLET
	case enum.PaymentMethodVNPAY:
		return orderv1.PaymentMethod_PAYMENT_METHOD_VNPAY
	default:
		return orderv1.PaymentMethod_PAYMENT_METHOD_UNSPECIFIED
	}
}

func ProtoToEnumPaymentMethod(pm orderv1.PaymentMethod) enum.PaymentMethod {
	switch pm {
	case orderv1.PaymentMethod_PAYMENT_METHOD_COD:
		return enum.PaymentMethodCOD
	case orderv1.PaymentMethod_PAYMENT_METHOD_BANK_TRANSFER:
		return enum.PaymentMethodBANK_TRANSFER
	case orderv1.PaymentMethod_PAYMENT_METHOD_CREDIT_CARD:
		return enum.PaymentMethodCREDIT_CARD
	case orderv1.PaymentMethod_PAYMENT_METHOD_E_WALLET:
		return enum.PaymentMethodE_WALLET
	case orderv1.PaymentMethod_PAYMENT_METHOD_VNPAY:
		return enum.PaymentMethodVNPAY
	default:
		return enum.PaymentMethodUNSPECIFIED
	}
}

func EnumToProtoPaymentStatus(ps enum.PaymentStatus) orderv1.PaymentStatus {
	switch ps {
	case enum.PaymentStatusPENDING:
		return orderv1.PaymentStatus_PAYMENT_STATUS_PENDING
	case enum.PaymentStatusPAID:
		return orderv1.PaymentStatus_PAYMENT_STATUS_PAID
	case enum.PaymentStatusFAILED:
		return orderv1.PaymentStatus_PAYMENT_STATUS_FAILED
	case enum.PaymentStatusREFUNDED:
		return orderv1.PaymentStatus_PAYMENT_STATUS_REFUNDED
	default:
		return orderv1.PaymentStatus_PAYMENT_STATUS_UNSPECIFIED
	}
}

func ProtoToEnumPaymentStatus(ps orderv1.PaymentStatus) enum.PaymentStatus {
	switch ps {
	case orderv1.PaymentStatus_PAYMENT_STATUS_PENDING:
		return enum.PaymentStatusPENDING
	case orderv1.PaymentStatus_PAYMENT_STATUS_PAID:
		return enum.PaymentStatusPAID
	case orderv1.PaymentStatus_PAYMENT_STATUS_FAILED:
		return enum.PaymentStatusFAILED
	case orderv1.PaymentStatus_PAYMENT_STATUS_REFUNDED:
		return enum.PaymentStatusREFUNDED
	default:
		return enum.PaymentStatusUNSPECIFIED
	}
}
