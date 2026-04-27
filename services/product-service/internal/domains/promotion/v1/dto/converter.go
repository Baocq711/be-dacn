package dto

import (
	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
)

// ---- Proto ↔ String (for HandlerMapper) ----

func ProtoToEnumDiscountType(dt productv1.DiscountType) enum.DiscountType {
	switch dt {
	case productv1.DiscountType_DISCOUNT_TYPE_PERCENTAGE:
		return enum.DiscountType_PERCENTAGE
	case productv1.DiscountType_DISCOUNT_TYPE_FIXED_AMOUNT:
		return enum.DiscountType_FIXED_AMOUNT
	default:
		return enum.DiscountType_UNSPECIFIED
	}
}

func EnumToProtoDiscountType(s enum.DiscountType) productv1.DiscountType {
	switch s {
	case enum.DiscountType_PERCENTAGE:
		return productv1.DiscountType_DISCOUNT_TYPE_PERCENTAGE
	case enum.DiscountType_FIXED_AMOUNT:
		return productv1.DiscountType_DISCOUNT_TYPE_FIXED_AMOUNT
	default:
		return productv1.DiscountType_DISCOUNT_TYPE_UNSPECIFIED
	}
}

func ProtoToEnumPromotionTargetType(tt productv1.PromotionTargetType) enum.PromotionTargetType {
	switch tt {
	case productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_PRODUCT:
		return enum.PromotionTargetType_PRODUCT
	case productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_ORDER:
		return enum.PromotionTargetType_ORDER
	case productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_CATEGORY:
		return enum.PromotionTargetType_CATEGORY
	default:
		return enum.PromotionTargetType_UNSPECIFIED
	}
}

func EnumToProtoPromotionTargetType(s enum.PromotionTargetType) productv1.PromotionTargetType {
	switch s {
	case enum.PromotionTargetType_PRODUCT:
		return productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_PRODUCT
	case enum.PromotionTargetType_ORDER:
		return productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_ORDER
	case enum.PromotionTargetType_CATEGORY:
		return productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_CATEGORY
	default:
		return productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_UNSPECIFIED
	}
}
