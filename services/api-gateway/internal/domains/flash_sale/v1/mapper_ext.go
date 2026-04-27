package v1

import (
	"strings"

	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
)

func FlashSaleStatusStringPtrToProtoPtr(value *string) *productv1.FlashSaleStatus {
	if value == nil {
		return nil
	}

	normalized := strings.NewReplacer("_", "", "-", "", " ", "").
		Replace(strings.ToLower(*value))

	var status productv1.FlashSaleStatus
	switch normalized {
	case "scheduled", "flashsalestatusscheduled":
		status = productv1.FlashSaleStatus_FLASH_SALE_STATUS_SCHEDULED
	case "active", "flashsalestatusactive":
		status = productv1.FlashSaleStatus_FLASH_SALE_STATUS_ACTIVE
	case "ended", "flashsalestatusended":
		status = productv1.FlashSaleStatus_FLASH_SALE_STATUS_ENDED
	default:
		status = productv1.FlashSaleStatus_FLASH_SALE_STATUS_UNSPECIFIED
	}

	return &status
}

func FlashSaleStatusProtoToString(value productv1.FlashSaleStatus) string {
	switch value {
	case productv1.FlashSaleStatus_FLASH_SALE_STATUS_SCHEDULED:
		return "scheduled"
	case productv1.FlashSaleStatus_FLASH_SALE_STATUS_ACTIVE:
		return "active"
	case productv1.FlashSaleStatus_FLASH_SALE_STATUS_ENDED:
		return "ended"
	default:
		return "unspecified"
	}
}
