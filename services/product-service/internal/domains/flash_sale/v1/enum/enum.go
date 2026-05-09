package enum

//go:generate go run github.com/dmarkham/enumer -type=FlashSaleStatus -sql -trimprefix=FlashSaleStatus_ -transform=lower -typederrors -output=enum_impl.go

type FlashSaleStatus int32

const (
	FlashSaleStatusSCHEDULED FlashSaleStatus = iota
	FlashSaleStatusACTIVE
	FlashSaleStatusENDED
)
