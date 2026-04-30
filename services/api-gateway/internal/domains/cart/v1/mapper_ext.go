package v1

import (
	"strings"

	cartv1 "github.com/Baocq711/be-dacn/shared/pb/cart/v1"
)

func cartStatusProtoToString(value cartv1.CartStatus) string {
	switch value {
	case cartv1.CartStatus_CART_STATUS_ACTIVE:
		return "active"
	case cartv1.CartStatus_CART_STATUS_CHECKED_OUT:
		return "checked_out"
	case cartv1.CartStatus_CART_STATUS_ABANDONED:
		return "abandoned"
	default:
		return "unspecified"
	}
}

func cartStatusStringToProto(value string) cartv1.CartStatus {
	normalized := strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(value))
	switch normalized {
	case "active", "cartstatusactive":
		return cartv1.CartStatus_CART_STATUS_ACTIVE
	case "checkedout", "cartstatuscheckedout":
		return cartv1.CartStatus_CART_STATUS_CHECKED_OUT
	case "abandoned", "cartstatusabandoned":
		return cartv1.CartStatus_CART_STATUS_ABANDONED
	default:
		return cartv1.CartStatus_CART_STATUS_UNSPECIFIED
	}
}
