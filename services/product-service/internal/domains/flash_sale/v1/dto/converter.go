package dto

import (
	flashSaleEnumV1 "github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/enum"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
)

func ProtoToEnumFlashSaleStatus(s productv1.FlashSaleStatus) flashSaleEnumV1.FlashSaleStatus {
	switch s {
	case productv1.FlashSaleStatus_FLASH_SALE_STATUS_SCHEDULED:
		return flashSaleEnumV1.FlashSaleStatus_SCHEDULED
	case productv1.FlashSaleStatus_FLASH_SALE_STATUS_ACTIVE:
		return flashSaleEnumV1.FlashSaleStatus_ACTIVE
	case productv1.FlashSaleStatus_FLASH_SALE_STATUS_ENDED:
		return flashSaleEnumV1.FlashSaleStatus_ENDED
	default:
		return flashSaleEnumV1.FlashSaleStatus_UNSPECIFIED
	}
}

func EnumToProtoFlashSaleStatus(s flashSaleEnumV1.FlashSaleStatus) productv1.FlashSaleStatus {
	switch s {
	case flashSaleEnumV1.FlashSaleStatus_SCHEDULED:
		return productv1.FlashSaleStatus_FLASH_SALE_STATUS_SCHEDULED
	case flashSaleEnumV1.FlashSaleStatus_ACTIVE:
		return productv1.FlashSaleStatus_FLASH_SALE_STATUS_ACTIVE
	case flashSaleEnumV1.FlashSaleStatus_ENDED:
		return productv1.FlashSaleStatus_FLASH_SALE_STATUS_ENDED
	default:
		return productv1.FlashSaleStatus_FLASH_SALE_STATUS_UNSPECIFIED
	}
}

func FlashSaleStatusToDB(s flashSaleEnumV1.FlashSaleStatus) flashSaleEnumV1.FlashSaleStatus {
	return s
}

func FlashSaleStatusFromDB(s flashSaleEnumV1.FlashSaleStatus) flashSaleEnumV1.FlashSaleStatus {
	return s
}
