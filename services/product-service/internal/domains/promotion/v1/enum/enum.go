package enum

//go:generate go run github.com/dmarkham/enumer -type=PromotionTargetType,DiscountType -sql -trimprefix=PromotionTargetType,DiscountType -transform=lower -linecomment -typederrors -output=enum_impl.go

type PromotionTargetType int

const (
	PromotionTargetTypePRODUCT PromotionTargetType = iota
	PromotionTargetTypeORDER
	PromotionTargetTypeCATEGORY
)

type DiscountType int

const (
	DiscountTypePERCENTAGE DiscountType = iota
	DiscountTypeFIXED_AMOUNT
)
