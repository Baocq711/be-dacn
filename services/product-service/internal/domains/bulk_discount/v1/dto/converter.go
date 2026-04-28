package dto

import (
	"github.com/Baocq711/be-dacn/product-service/internal/domains/bulk_discount/v1/enum"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
)

func ProtoToEnumBulkDiscountTargetType(t productv1.BulkDiscountTargetType) enum.BulkDiscountTargetType {
	switch t {
	case productv1.BulkDiscountTargetType_BULK_DISCOUNT_TARGET_TYPE_PRODUCT:
		return enum.BulkDiscountTargetTypePRODUCT
	case productv1.BulkDiscountTargetType_BULK_DISCOUNT_TARGET_TYPE_CATEGORY:
		return enum.BulkDiscountTargetTypeCATEGORY
	default:
		return enum.BulkDiscountTargetTypeUNSPECIFIED
	}
}

func EnumToProtoBulkDiscountTargetType(t enum.BulkDiscountTargetType) productv1.BulkDiscountTargetType {
	switch t {
	case enum.BulkDiscountTargetTypePRODUCT:
		return productv1.BulkDiscountTargetType_BULK_DISCOUNT_TARGET_TYPE_PRODUCT
	case enum.BulkDiscountTargetTypeCATEGORY:
		return productv1.BulkDiscountTargetType_BULK_DISCOUNT_TARGET_TYPE_CATEGORY
	default:
		return productv1.BulkDiscountTargetType_BULK_DISCOUNT_TARGET_TYPE_UNSPECIFIED
	}
}
