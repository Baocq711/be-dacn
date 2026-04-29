package dto

import (
	"github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/enum"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
)

func EnumToProtoOrderStatus(os enum.OrderStatus) orderv1.OrderStatus {
	switch os {
	case enum.OrderStatusPENDING:
		return orderv1.OrderStatus_ORDER_STATUS_PENDING
	case enum.OrderStatusCONFIRMED:
		return orderv1.OrderStatus_ORDER_STATUS_CONFIRMED
	case enum.OrderStatusPACKING:
		return orderv1.OrderStatus_ORDER_STATUS_PACKING
	case enum.OrderStatusHANDED_TO_CARRIER:
		return orderv1.OrderStatus_ORDER_STATUS_HANDED_TO_CARRIER
	case enum.OrderStatusDELIVERING:
		return orderv1.OrderStatus_ORDER_STATUS_DELIVERING
	case enum.OrderStatusCOMPLETED:
		return orderv1.OrderStatus_ORDER_STATUS_COMPLETED
	case enum.OrderStatusCANCELLED:
		return orderv1.OrderStatus_ORDER_STATUS_CANCELLED
	case enum.OrderStatusRETURNED:
		return orderv1.OrderStatus_ORDER_STATUS_RETURNED
	case enum.OrderStatusREFUNDED:
		return orderv1.OrderStatus_ORDER_STATUS_REFUNDED
	default:
		return orderv1.OrderStatus_ORDER_STATUS_UNSPECIFIED
	}
}

func ProtoToEnumOrderStatus(os orderv1.OrderStatus) enum.OrderStatus {
	switch os {
	case orderv1.OrderStatus_ORDER_STATUS_PENDING:
		return enum.OrderStatusPENDING
	case orderv1.OrderStatus_ORDER_STATUS_CONFIRMED:
		return enum.OrderStatusCONFIRMED
	case orderv1.OrderStatus_ORDER_STATUS_PACKING:
		return enum.OrderStatusPACKING
	case orderv1.OrderStatus_ORDER_STATUS_HANDED_TO_CARRIER:
		return enum.OrderStatusHANDED_TO_CARRIER
	case orderv1.OrderStatus_ORDER_STATUS_DELIVERING:
		return enum.OrderStatusDELIVERING
	case orderv1.OrderStatus_ORDER_STATUS_COMPLETED:
		return enum.OrderStatusCOMPLETED
	case orderv1.OrderStatus_ORDER_STATUS_CANCELLED:
		return enum.OrderStatusCANCELLED
	case orderv1.OrderStatus_ORDER_STATUS_RETURNED:
		return enum.OrderStatusRETURNED
	case orderv1.OrderStatus_ORDER_STATUS_REFUNDED:
		return enum.OrderStatusREFUNDED
	default:
		return enum.OrderStatusUNSPECIFIED
	}
}

func EnumToProtoOrderType(ot enum.OrderType) orderv1.OrderType {
	switch ot {
	case enum.OrderTypeSTANDARD:
		return orderv1.OrderType_ORDER_TYPE_STANDARD
	case enum.OrderTypeEXCHANGE:
		return orderv1.OrderType_ORDER_TYPE_EXCHANGE
	case enum.OrderTypeRETURN:
		return orderv1.OrderType_ORDER_TYPE_RETURN
	default:
		return orderv1.OrderType_ORDER_TYPE_UNSPECIFIED
	}
}

func ProtoToEnumOrderType(ot orderv1.OrderType) enum.OrderType {
	switch ot {
	case orderv1.OrderType_ORDER_TYPE_STANDARD:
		return enum.OrderTypeSTANDARD
	case orderv1.OrderType_ORDER_TYPE_EXCHANGE:
		return enum.OrderTypeEXCHANGE
	case orderv1.OrderType_ORDER_TYPE_RETURN:
		return enum.OrderTypeRETURN
	default:
		return enum.OrderTypeUNSPECIFIED
	}
}

func EnumToProtoRelationType(rt enum.RelationType) orderv1.RelationType {
	switch rt {
	case enum.RelationTypeEXCHANGE:
		return orderv1.RelationType_RELATION_TYPE_EXCHANGE
	case enum.RelationTypeRETURN:
		return orderv1.RelationType_RELATION_TYPE_RETURN
	case enum.RelationTypeSPLIT:
		return orderv1.RelationType_RELATION_TYPE_SPLIT
	case enum.RelationTypeMERGE:
		return orderv1.RelationType_RELATION_TYPE_MERGE
	default:
		return orderv1.RelationType_RELATION_TYPE_UNSPECIFIED
	}
}

func ProtoToEnumRelationType(rt orderv1.RelationType) enum.RelationType {
	switch rt {
	case orderv1.RelationType_RELATION_TYPE_EXCHANGE:
		return enum.RelationTypeEXCHANGE
	case orderv1.RelationType_RELATION_TYPE_RETURN:
		return enum.RelationTypeRETURN
	case orderv1.RelationType_RELATION_TYPE_SPLIT:
		return enum.RelationTypeSPLIT
	case orderv1.RelationType_RELATION_TYPE_MERGE:
		return enum.RelationTypeMERGE
	default:
		return enum.RelationTypeUNSPECIFIED
	}
}

func EnumToProtoItemType(it enum.ItemType) orderv1.ItemType {
	switch it {
	case enum.ItemTypeSALE:
		return orderv1.ItemType_ITEM_TYPE_SALE
	case enum.ItemTypeRETURN:
		return orderv1.ItemType_ITEM_TYPE_RETURN
	case enum.ItemTypeEXCHANGE:
		return orderv1.ItemType_ITEM_TYPE_EXCHANGE
	default:
		return orderv1.ItemType_ITEM_TYPE_UNSPECIFIED
	}
}

func ProtoToEnumItemType(it orderv1.ItemType) enum.ItemType {
	switch it {
	case orderv1.ItemType_ITEM_TYPE_SALE:
		return enum.ItemTypeSALE
	case orderv1.ItemType_ITEM_TYPE_RETURN:
		return enum.ItemTypeRETURN
	case orderv1.ItemType_ITEM_TYPE_EXCHANGE:
		return enum.ItemTypeEXCHANGE
	default:
		return enum.ItemTypeUNSPECIFIED
	}
}
