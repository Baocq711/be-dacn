package enum

//go:generate go run github.com/dmarkham/enumer -type=FlashSaleStatus -sql -trimprefix=FlashSaleStatus_ -transform=lower -linecomment -typederrors -output=enum_impl.go

type FlashSaleStatus int32

const (
	FlashSaleStatus_UNSPECIFIED FlashSaleStatus = iota
	FlashSaleStatus_SCHEDULED                   // scheduled
	FlashSaleStatus_ACTIVE                      // active
	FlashSaleStatus_ENDED                       // ended
)
