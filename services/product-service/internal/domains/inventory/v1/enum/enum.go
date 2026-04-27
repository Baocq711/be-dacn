package enum

//go:generate go run github.com/dmarkham/enumer -type=StockMovementType -sql -trimprefix=StockMovementType -transform=upper -linecomment -typederrors -output=enum_impl.go

type StockMovementType int32

const (
	StockMovementType_UNSPECIFIED StockMovementType = iota
	StockMovementType_RESTOCK
	StockMovementType_RESERVE
	StockMovementType_RELEASE
	StockMovementType_DEDUCT
	StockMovementType_ADJUSTMENT
	StockMovementType_RETURN
)
