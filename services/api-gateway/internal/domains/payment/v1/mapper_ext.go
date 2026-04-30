package v1

import (
	"strings"

	"github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1/enum"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
)

func normalizeEnum(value string) string {
	return strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(value))
}

func PaymentMethodStringToProto(value string) enum.PaymentMethod {
	switch normalizeEnum(value) {
	case "cod":
		return enum.PaymentMethod_COD
	case "banktransfer":
		return enum.PaymentMethod_BANK_TRANSFER
	case "creditcard":
		return enum.PaymentMethod_CREDIT_CARD
	case "ewallet":
		return enum.PaymentMethod_E_WALLET
	case "vnpay":
		return enum.PaymentMethod_VNPAY
	default:
		return enum.PaymentMethod_UNSPECIFIED
	}
}
func PaymentMethodProtoToString(value enum.PaymentMethod) string {
	switch value {
	case enum.PaymentMethod_COD:
		return "cod"
	case enum.PaymentMethod_BANK_TRANSFER:
		return "bank_transfer"
	case enum.PaymentMethod_CREDIT_CARD:
		return "credit_card"
	case enum.PaymentMethod_E_WALLET:
		return "e_wallet"
	case enum.PaymentMethod_VNPAY:
		return "vnpay"
	default:
		return "unspecified"
	}
}

func PaymentStatusStringToProto(value string) enum.PaymentStatus {
	switch normalizeEnum(value) {
	case "pending":
		return enum.PaymentStatus_PENDING
	case "paid":
		return enum.PaymentStatus_PAID
	case "failed":
		return enum.PaymentStatus_FAILED
	case "refunded":
		return enum.PaymentStatus_REFUNDED
	default:
		return enum.PaymentStatus_UNSPECIFIED
	}
}

func PaymentStatusProtoToString(value enum.PaymentStatus) string {
	switch value {
	case enum.PaymentStatus_PENDING:
		return "pending"
	case enum.PaymentStatus_PAID:
		return "paid"
	case enum.PaymentStatus_FAILED:
		return "failed"
	case enum.PaymentStatus_REFUNDED:
		return "refunded"
	default:
		return "unspecified"
	}
}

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
