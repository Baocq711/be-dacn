package enum

//go:generate go run github.com/dmarkham/enumer -type=BulkDiscountTargetType -sql -trimprefix=BulkDiscountTargetType -transform=lower -linecomment -typederrors -output=enum_impl.go

type BulkDiscountTargetType int

const (
	BulkDiscountTargetTypePRODUCT BulkDiscountTargetType = iota
	BulkDiscountTargetTypeCATEGORY
)
