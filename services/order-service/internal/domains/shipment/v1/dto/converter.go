package dto

import (
	"github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
)

func EnumToProtoShipmentStatus(ss enum.ShipmentStatus) orderv1.ShipmentStatus {
	switch ss {
	case enum.ShipmentStatus_PENDING:
		return orderv1.ShipmentStatus_SHIPMENT_STATUS_PENDING
	case enum.ShipmentStatus_SHIPPED:
		return orderv1.ShipmentStatus_SHIPMENT_STATUS_SHIPPED
	case enum.ShipmentStatus_IN_TRANSIT:
		return orderv1.ShipmentStatus_SHIPMENT_STATUS_IN_TRANSIT
	case enum.ShipmentStatus_DELIVERED:
		return orderv1.ShipmentStatus_SHIPMENT_STATUS_DELIVERED
	case enum.ShipmentStatus_RETURNED:
		return orderv1.ShipmentStatus_SHIPMENT_STATUS_RETURNED
	default:
		return orderv1.ShipmentStatus_SHIPMENT_STATUS_UNSPECIFIED
	}
}

func ProtoToEnumShipmentStatus(ss orderv1.ShipmentStatus) enum.ShipmentStatus {
	switch ss {
	case orderv1.ShipmentStatus_SHIPMENT_STATUS_PENDING:
		return enum.ShipmentStatus_PENDING
	case orderv1.ShipmentStatus_SHIPMENT_STATUS_SHIPPED:
		return enum.ShipmentStatus_SHIPPED
	case orderv1.ShipmentStatus_SHIPMENT_STATUS_IN_TRANSIT:
		return enum.ShipmentStatus_IN_TRANSIT
	case orderv1.ShipmentStatus_SHIPMENT_STATUS_DELIVERED:
		return enum.ShipmentStatus_DELIVERED
	case orderv1.ShipmentStatus_SHIPMENT_STATUS_RETURNED:
		return enum.ShipmentStatus_RETURNED
	default:
		return enum.ShipmentStatus_UNSPECIFIED
	}
}
