package dto

import (
	"github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/enum"
	cartv1 "github.com/Baocq711/be-dacn/shared/pb/cart/v1"
)

func EnumToProtoCartStatus(source enum.CartStatus) cartv1.CartStatus {
	switch source {
	case enum.CartStatusACTIVE:
		return cartv1.CartStatus_CART_STATUS_ACTIVE
	case enum.CartStatusCHECKED_OUT:
		return cartv1.CartStatus_CART_STATUS_CHECKED_OUT
	case enum.CartStatusABANDONED:
		return cartv1.CartStatus_CART_STATUS_ABANDONED
	default:
		return cartv1.CartStatus_CART_STATUS_UNSPECIFIED
	}
}

func ProtoToEnumCartStatus(source cartv1.CartStatus) enum.CartStatus {
	switch source {
	case cartv1.CartStatus_CART_STATUS_ACTIVE:
		return enum.CartStatusACTIVE
	case cartv1.CartStatus_CART_STATUS_CHECKED_OUT:
		return enum.CartStatusCHECKED_OUT
	case cartv1.CartStatus_CART_STATUS_ABANDONED:
		return enum.CartStatusABANDONED
	default:
		return enum.CartStatusUNSPECIFIED
	}
}
