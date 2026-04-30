package enum

//go:generate go run github.com/dmarkham/enumer -type=ShipmentStatus -sql -trimprefix=ShipmentStatus_ -transform=upper -linecomment -typederrors -output=enum_impl.go

type ShipmentStatus int

const (
	ShipmentStatus_UNSPECIFIED ShipmentStatus = iota
	ShipmentStatus_PENDING
	ShipmentStatus_SHIPPED
	ShipmentStatus_IN_TRANSIT
	ShipmentStatus_DELIVERED
	ShipmentStatus_RETURNED
)
