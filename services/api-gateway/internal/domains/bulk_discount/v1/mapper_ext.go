package v1

import (
	"strings"

	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
)

func DiscountTypeStringToProto(value string) productv1.DiscountType {
	normalized := strings.NewReplacer("_", "", "-", "", " ", "").
		Replace(strings.ToLower(value))

	switch normalized {
	case "percentage", "discounttypepercentage":
		return productv1.DiscountType_DISCOUNT_TYPE_PERCENTAGE
	case "fixedamount", "fixed", "discounttypefixedamount":
		return productv1.DiscountType_DISCOUNT_TYPE_FIXED_AMOUNT
	default:
		return productv1.DiscountType_DISCOUNT_TYPE_UNSPECIFIED
	}
}

func DiscountTypeProtoToString(value productv1.DiscountType) string {
	switch value {
	case productv1.DiscountType_DISCOUNT_TYPE_PERCENTAGE:
		return "percentage"
	case productv1.DiscountType_DISCOUNT_TYPE_FIXED_AMOUNT:
		return "fixed_amount"
	default:
		return "unspecified"
	}
}
