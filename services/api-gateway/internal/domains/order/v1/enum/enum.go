package enum

//go:generate go run github.com/dmarkham/enumer -type=OrderStatus,OrderType,RelationType,ItemType -sql -trimprefix=OrderStatus,OrderType,RelationType,ItemType -transform=upper -linecomment -typederrors -output=enum_impl.go

type OrderStatus int

const (
	OrderStatusUNSPECIFIED OrderStatus = iota
	OrderStatusPENDING
	OrderStatusCONFIRMED
	OrderStatusPACKING
	OrderStatusHANDED_TO_CARRIER
	OrderStatusDELIVERING
	OrderStatusCOMPLETED
	OrderStatusCANCELLED
	OrderStatusRETURNED
	OrderStatusREFUNDED
)

type OrderType int

const (
	OrderTypeUNSPECIFIED OrderType = iota
	OrderTypeSTANDARD
	OrderTypeEXCHANGE
	OrderTypeRETURN
)

type RelationType int

const (
	RelationTypeUNSPECIFIED RelationType = iota
	RelationTypeEXCHANGE
	RelationTypeRETURN
	RelationTypeSPLIT
	RelationTypeMERGE
)

type ItemType int

const (
	ItemTypeUNSPECIFIED ItemType = iota
	ItemTypeSALE
	ItemTypeRETURN
	ItemTypeEXCHANGE
)
