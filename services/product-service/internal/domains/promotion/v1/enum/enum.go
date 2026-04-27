package enum

//go:generate go run github.com/dmarkham/enumer -type=PromotionTargetType,DiscountType -sql -trimprefix=PromotionTargetType,DiscountType -transform=upper -linecomment -typederrors -output=enum_impl.go

type PromotionTargetType int

const (
	PromotionTargetType_UNSPECIFIED PromotionTargetType = iota
	PromotionTargetType_PRODUCT
	PromotionTargetType_ORDER
	PromotionTargetType_CATEGORY
)

type DiscountType int

const (
	DiscountType_UNSPECIFIED DiscountType = iota
	DiscountType_PERCENTAGE
	DiscountType_FIXED_AMOUNT
)
