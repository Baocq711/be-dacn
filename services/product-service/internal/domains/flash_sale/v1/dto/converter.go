package dto

import (
	"github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/enum"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
)

func ProtoToEnumFlashSaleStatus(s productv1.FlashSaleStatus) enum.FlashSaleStatus {
	switch s {
	case productv1.FlashSaleStatus_FLASH_SALE_STATUS_SCHEDULED:
		return enum.FlashSaleStatus_SCHEDULED
	case productv1.FlashSaleStatus_FLASH_SALE_STATUS_ACTIVE:
		return enum.FlashSaleStatus_ACTIVE
	case productv1.FlashSaleStatus_FLASH_SALE_STATUS_ENDED:
		return enum.FlashSaleStatus_ENDED
	default:
		return enum.FlashSaleStatus_UNSPECIFIED
	}
}

func EnumToProtoFlashSaleStatus(s enum.FlashSaleStatus) productv1.FlashSaleStatus {
	switch s {
	case enum.FlashSaleStatus_SCHEDULED:
		return productv1.FlashSaleStatus_FLASH_SALE_STATUS_SCHEDULED
	case enum.FlashSaleStatus_ACTIVE:
		return productv1.FlashSaleStatus_FLASH_SALE_STATUS_ACTIVE
	case enum.FlashSaleStatus_ENDED:
		return productv1.FlashSaleStatus_FLASH_SALE_STATUS_ENDED
	default:
		return productv1.FlashSaleStatus_FLASH_SALE_STATUS_UNSPECIFIED
	}
}
