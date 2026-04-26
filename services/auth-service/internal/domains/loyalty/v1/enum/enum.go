package enum

//go:generate go run github.com/dmarkham/enumer -type=PointTransactionType -sql -trimprefix=PointTransactionType_ -transform=upper -linecomment -typederrors -output=enum_impl.go

type PointTransactionType int

const (
	PointTransactionType_UNSPECIFIED PointTransactionType = iota
	PointTransactionType_EARN
	PointTransactionType_REDEEM
	PointTransactionType_EXPIRE
	PointTransactionType_ADJUST
)
