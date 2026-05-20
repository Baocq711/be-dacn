package enum

//go:generate go run github.com/dmarkham/enumer -type=OrderStatus,OrderType,RelationType,ItemType -sql -trimprefix=OrderStatus,OrderType,RelationType,ItemType -transform=lower -linecomment -typederrors -output=enum_impl.go

type OrderStatus int

const (
	OrderStatusPENDING OrderStatus = iota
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
	OrderTypeSTANDARD OrderType = iota
	OrderTypeEXCHANGE
	OrderTypeRETURN
)

type RelationType int

const (
	RelationTypeEXCHANGE RelationType = iota
	RelationTypeRETURN
	RelationTypeSPLIT
	RelationTypeMERGE
)

type ItemType int

const (
	ItemTypeSALE ItemType = iota
	ItemTypeRETURN
	ItemTypeEXCHANGE
)
