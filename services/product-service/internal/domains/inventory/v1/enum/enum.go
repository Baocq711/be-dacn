package enum

//go:generate go run github.com/dmarkham/enumer -type=StockMovementType -sql -trimprefix=StockMovementType -transform=lower -linecomment -typederrors -output=enum_impl.go

type StockMovementType int32

const (
	StockMovementTypeRESTOCK StockMovementType = iota
	StockMovementTypeRESERVE
	StockMovementTypeRELEASE
	StockMovementTypeDEDUCT
	StockMovementTypeADJUSTMENT
	StockMovementTypeRETURN
)
