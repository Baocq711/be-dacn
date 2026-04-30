package v1

import (
	"strings"

	"github.com/Baocq711/be-dacn/api-gateway/internal/domains/order/v1/enum"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
)

func normalizeEnum(value string) string {
	return strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(value))
}

func OrderStatusStringToProto(value string) enum.OrderStatus {
	switch normalizeEnum(value) {
	case "pending":
		return enum.OrderStatusPENDING
	case "confirmed":
		return enum.OrderStatusCONFIRMED
	case "packing":
		return enum.OrderStatusPACKING
	case "handedtocarrier":
		return enum.OrderStatusHANDED_TO_CARRIER
	case "delivering":
		return enum.OrderStatusDELIVERING
	case "completed":
		return enum.OrderStatusCOMPLETED
	case "cancelled", "canceled":
		return enum.OrderStatusCANCELLED
	case "returned":
		return enum.OrderStatusRETURNED
	case "refunded":
		return enum.OrderStatusREFUNDED
	default:
		return enum.OrderStatusUNSPECIFIED
	}
}

func OrderStatusProtoToString(value enum.OrderStatus) string {
	switch value {
	case enum.OrderStatusPENDING:
		return "pending"
	case enum.OrderStatusCONFIRMED:
		return "confirmed"
	case enum.OrderStatusPACKING:
		return "packing"
	case enum.OrderStatusHANDED_TO_CARRIER:
		return "handed_to_carrier"
	case enum.OrderStatusDELIVERING:
		return "delivering"
	case enum.OrderStatusCOMPLETED:
		return "completed"
	case enum.OrderStatusCANCELLED:
		return "cancelled"
	case enum.OrderStatusRETURNED:
		return "returned"
	case enum.OrderStatusREFUNDED:
		return "refunded"
	default:
		return "unspecified"
	}
}

func OrderTypeStringToProto(value string) enum.OrderType {
	switch normalizeEnum(value) {
	case "standard":
		return enum.OrderTypeSTANDARD
	case "exchange":
		return enum.OrderTypeEXCHANGE
	case "return":
		return enum.OrderTypeRETURN
	default:
		return enum.OrderTypeUNSPECIFIED
	}
}

func OrderTypeProtoToString(value enum.OrderType) string {
	switch value {
	case enum.OrderTypeSTANDARD:
		return "standard"
	case enum.OrderTypeEXCHANGE:
		return "exchange"
	case enum.OrderTypeRETURN:
		return "return"
	default:
		return "unspecified"
	}
}

func ItemTypeProtoToString(value enum.ItemType) string {
	switch value {
	case enum.ItemTypeSALE:
		return "sale"
	case enum.ItemTypeRETURN:
		return "return"
	case enum.ItemTypeEXCHANGE:
		return "exchange"
	default:
		return "unspecified"
	}
}

func RelationTypeProtoToString(value enum.RelationType) string {
	switch value {
	case enum.RelationTypeEXCHANGE:
		return "exchange"
	case enum.RelationTypeRETURN:
		return "return"
	case enum.RelationTypeSPLIT:
		return "split"
	case enum.RelationTypeMERGE:
		return "merge"
	default:
		return "unspecified"
	}
}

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
