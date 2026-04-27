package enum

//go:generate go run github.com/dmarkham/enumer -type=BulkDiscountTargetType -sql -trimprefix=BulkDiscountTargetType -transform=upper -linecomment -typederrors -output=enum_impl.go

type BulkDiscountTargetType int

const (
	BulkDiscountTargetTypeUNSPECIFIED BulkDiscountTargetType = 0
	BulkDiscountTargetTypePRODUCT     BulkDiscountTargetType = 1
	BulkDiscountTargetTypeCATEGORY    BulkDiscountTargetType = 2
)
