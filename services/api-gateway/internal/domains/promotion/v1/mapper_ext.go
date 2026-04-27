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

func PromotionTargetTypeStringToProto(value string) productv1.PromotionTargetType {
	normalized := strings.NewReplacer("_", "", "-", "", " ", "").
		Replace(strings.ToLower(value))

	switch normalized {
	case "product", "promotiontargettypeproduct":
		return productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_PRODUCT
	case "order", "promotiontargettypeorder":
		return productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_ORDER
	case "category", "promotiontargettypecategory":
		return productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_CATEGORY
	default:
		return productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_UNSPECIFIED
	}
}

func PromotionTargetTypeStringPtrToProtoPtr(value *string) *productv1.PromotionTargetType {
	if value == nil {
		return nil
	}

	targetType := PromotionTargetTypeStringToProto(*value)
	return &targetType
}

func PromotionTargetTypeProtoToString(value productv1.PromotionTargetType) string {
	switch value {
	case productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_PRODUCT:
		return "product"
	case productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_ORDER:
		return "order"
	case productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_CATEGORY:
		return "category"
	default:
		return "unspecified"
	}
}
