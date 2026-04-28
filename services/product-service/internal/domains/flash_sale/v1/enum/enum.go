package enum

//go:generate go run github.com/dmarkham/enumer -type=FlashSaleStatus -sql -trimprefix=FlashSaleStatus_ -transform=upper -typederrors -output=enum_impl.go

type FlashSaleStatus int32

const (
	FlashSaleStatus_UNSPECIFIED FlashSaleStatus = iota
	FlashSaleStatus_SCHEDULED
	FlashSaleStatus_ACTIVE
	FlashSaleStatus_ENDED
)
