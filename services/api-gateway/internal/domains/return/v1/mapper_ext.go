package v1

import orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"

func StatusStringToProto(value string) orderv1.ReturnStatus {
	switch value {
	case "pending_approval":
		return orderv1.ReturnStatus_RETURN_STATUS_PENDING_APPROVAL
	case "approved":
		return orderv1.ReturnStatus_RETURN_STATUS_APPROVED
	case "rejected":
		return orderv1.ReturnStatus_RETURN_STATUS_REJECTED
	case "received":
		return orderv1.ReturnStatus_RETURN_STATUS_RECEIVED
	case "refunded":
		return orderv1.ReturnStatus_RETURN_STATUS_REFUNDED
	case "cancelled":
		return orderv1.ReturnStatus_RETURN_STATUS_CANCELLED
	default:
		return orderv1.ReturnStatus_RETURN_STATUS_UNSPECIFIED
	}
}

func StatusProtoToString(value orderv1.ReturnStatus) string {
	switch value {
	case orderv1.ReturnStatus_RETURN_STATUS_PENDING_APPROVAL:
		return "pending_approval"
	case orderv1.ReturnStatus_RETURN_STATUS_APPROVED:
		return "approved"
	case orderv1.ReturnStatus_RETURN_STATUS_REJECTED:
		return "rejected"
	case orderv1.ReturnStatus_RETURN_STATUS_RECEIVED:
		return "received"
	case orderv1.ReturnStatus_RETURN_STATUS_REFUNDED:
		return "refunded"
	case orderv1.ReturnStatus_RETURN_STATUS_CANCELLED:
		return "cancelled"
	default:
		return "unspecified"
	}
}

func ReasonCodeStringToProto(value string) orderv1.ReturnReasonCode {
	switch value {
	case "wrong_size":
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_WRONG_SIZE
	case "wrong_item":
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_WRONG_ITEM
	case "defective":
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_DEFECTIVE
	case "not_as_described":
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_NOT_AS_DESCRIBED
	case "damaged_in_transit":
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_DAMAGED_IN_TRANSIT
	case "changed_mind":
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_CHANGED_MIND
	case "other":
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_OTHER
	default:
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_UNSPECIFIED
	}
}

func ReasonCodeProtoToString(value orderv1.ReturnReasonCode) string {
	switch value {
	case orderv1.ReturnReasonCode_RETURN_REASON_CODE_WRONG_SIZE:
		return "wrong_size"
	case orderv1.ReturnReasonCode_RETURN_REASON_CODE_WRONG_ITEM:
		return "wrong_item"
	case orderv1.ReturnReasonCode_RETURN_REASON_CODE_DEFECTIVE:
		return "defective"
	case orderv1.ReturnReasonCode_RETURN_REASON_CODE_NOT_AS_DESCRIBED:
		return "not_as_described"
	case orderv1.ReturnReasonCode_RETURN_REASON_CODE_DAMAGED_IN_TRANSIT:
		return "damaged_in_transit"
	case orderv1.ReturnReasonCode_RETURN_REASON_CODE_CHANGED_MIND:
		return "changed_mind"
	case orderv1.ReturnReasonCode_RETURN_REASON_CODE_OTHER:
		return "other"
	default:
		return "unspecified"
	}
}

func RefundMethodStringToProto(value string) orderv1.RefundMethod {
	switch value {
	case "original":
		return orderv1.RefundMethod_REFUND_METHOD_ORIGINAL
	case "loyalty":
		return orderv1.RefundMethod_REFUND_METHOD_LOYALTY
	default:
		return orderv1.RefundMethod_REFUND_METHOD_UNSPECIFIED
	}
}

func RefundMethodProtoToString(value orderv1.RefundMethod) string {
	switch value {
	case orderv1.RefundMethod_REFUND_METHOD_ORIGINAL:
		return "original"
	case orderv1.RefundMethod_REFUND_METHOD_LOYALTY:
		return "loyalty"
	default:
		return "unspecified"
	}
}

func ItemConditionStringToProto(value string) orderv1.ReturnItemCondition {
	switch value {
	case "new":
		return orderv1.ReturnItemCondition_RETURN_ITEM_CONDITION_NEW
	case "used":
		return orderv1.ReturnItemCondition_RETURN_ITEM_CONDITION_USED
	case "damaged":
		return orderv1.ReturnItemCondition_RETURN_ITEM_CONDITION_DAMAGED
	default:
		return orderv1.ReturnItemCondition_RETURN_ITEM_CONDITION_UNSPECIFIED
	}
}

func ItemConditionProtoToString(value orderv1.ReturnItemCondition) string {
	switch value {
	case orderv1.ReturnItemCondition_RETURN_ITEM_CONDITION_NEW:
		return "new"
	case orderv1.ReturnItemCondition_RETURN_ITEM_CONDITION_USED:
		return "used"
	case orderv1.ReturnItemCondition_RETURN_ITEM_CONDITION_DAMAGED:
		return "damaged"
	default:
		return "unspecified"
	}
}
