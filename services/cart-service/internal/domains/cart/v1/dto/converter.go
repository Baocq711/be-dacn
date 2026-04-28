package dto

import (
	"github.com/Baocq711/be-dacn/cart-service/internal/domains/cart/v1/enum"
	cartv1 "github.com/Baocq711/be-dacn/shared/pb/cart/v1"
)

func EnumToProtoCartStatus(source enum.CartStatus) cartv1.CartStatus {
	switch source {
	case enum.CartStatusActive:
		return cartv1.CartStatus_CART_STATUS_ACTIVE
	case enum.CartStatusCheckedOut:
		return cartv1.CartStatus_CART_STATUS_CHECKED_OUT
	case enum.CartStatusAbandoned:
		return cartv1.CartStatus_CART_STATUS_ABANDONED
	default:
		return cartv1.CartStatus_CART_STATUS_UNSPECIFIED
	}
}

func ProtoToEnumCartStatus(source cartv1.CartStatus) enum.CartStatus {
	switch source {
	case cartv1.CartStatus_CART_STATUS_ACTIVE:
		return enum.CartStatusActive
	case cartv1.CartStatus_CART_STATUS_CHECKED_OUT:
		return enum.CartStatusCheckedOut
	case cartv1.CartStatus_CART_STATUS_ABANDONED:
		return enum.CartStatusAbandoned
	default:
		return enum.CartStatusUnspecified
	}
}
