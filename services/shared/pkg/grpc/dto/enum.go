package dto

//go:generate go run github.com/dmarkham/enumer -type=Order -sql -trimprefix=Order_ -transform=upper -linecomment -typederrors -output=enum_impl.go

type Order int32

const (
	Order_DESC Order = 0
	Order_ASC  Order = 1
)
