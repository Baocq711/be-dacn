package dto

import (
	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/enum"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
)

func ProtoToEnumPromotionTargetType(t productv1.PromotionTargetType) enum.PromotionTargetType {
	switch t {
	case productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_PRODUCT:
		return enum.PromotionTargetTypePRODUCT
	case productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_ORDER:
		return enum.PromotionTargetTypeORDER
	case productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_CATEGORY:
		return enum.PromotionTargetTypeCATEGORY
	default:
		return -1
	}
}

func EnumToProtoPromotionTargetType(t enum.PromotionTargetType) productv1.PromotionTargetType {
	switch t {
	case enum.PromotionTargetTypePRODUCT:
		return productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_PRODUCT
	case enum.PromotionTargetTypeORDER:
		return productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_ORDER
	case enum.PromotionTargetTypeCATEGORY:
		return productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_CATEGORY
	default:
		return productv1.PromotionTargetType_PROMOTION_TARGET_TYPE_UNSPECIFIED
	}
}

func ProtoToEnumDiscountType(t productv1.DiscountType) enum.DiscountType {
	switch t {
	case productv1.DiscountType_DISCOUNT_TYPE_PERCENTAGE:
		return enum.DiscountTypePERCENTAGE
	case productv1.DiscountType_DISCOUNT_TYPE_FIXED_AMOUNT:
		return enum.DiscountTypeFIXED_AMOUNT
	default:
		return -1
	}
}

func EnumToProtoDiscountType(t enum.DiscountType) productv1.DiscountType {
	switch t {
	case enum.DiscountTypePERCENTAGE:
		return productv1.DiscountType_DISCOUNT_TYPE_PERCENTAGE
	case enum.DiscountTypeFIXED_AMOUNT:
		return productv1.DiscountType_DISCOUNT_TYPE_FIXED_AMOUNT
	default:
		return productv1.DiscountType_DISCOUNT_TYPE_UNSPECIFIED
	}
}

func PromotionTargetTypeToDB(t enum.PromotionTargetType) enum.PromotionTargetType {
	return t
}

func PromotionTargetTypeFromDB(t enum.PromotionTargetType) enum.PromotionTargetType {
	return t
}

func DiscountTypeToDB(t enum.DiscountType) enum.DiscountType {
	return t
}

func DiscountTypeFromDB(t enum.DiscountType) enum.DiscountType {
	return t
}
