package dto

import (
	returnEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/return/v1/enum"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
)

func EnumToProtoReturnStatus(s returnEnumV1.ReturnStatus) orderv1.ReturnStatus {
	switch s {
	case returnEnumV1.ReturnStatusPENDING_APPROVAL:
		return orderv1.ReturnStatus_RETURN_STATUS_PENDING_APPROVAL
	case returnEnumV1.ReturnStatusAPPROVED:
		return orderv1.ReturnStatus_RETURN_STATUS_APPROVED
	case returnEnumV1.ReturnStatusREJECTED:
		return orderv1.ReturnStatus_RETURN_STATUS_REJECTED
	case returnEnumV1.ReturnStatusRECEIVED:
		return orderv1.ReturnStatus_RETURN_STATUS_RECEIVED
	case returnEnumV1.ReturnStatusREFUNDED:
		return orderv1.ReturnStatus_RETURN_STATUS_REFUNDED
	case returnEnumV1.ReturnStatusCANCELLED:
		return orderv1.ReturnStatus_RETURN_STATUS_CANCELLED
	default:
		return orderv1.ReturnStatus_RETURN_STATUS_UNSPECIFIED
	}
}

func ProtoToEnumReturnStatus(s orderv1.ReturnStatus) returnEnumV1.ReturnStatus {
	switch s {
	case orderv1.ReturnStatus_RETURN_STATUS_PENDING_APPROVAL:
		return returnEnumV1.ReturnStatusPENDING_APPROVAL
	case orderv1.ReturnStatus_RETURN_STATUS_APPROVED:
		return returnEnumV1.ReturnStatusAPPROVED
	case orderv1.ReturnStatus_RETURN_STATUS_REJECTED:
		return returnEnumV1.ReturnStatusREJECTED
	case orderv1.ReturnStatus_RETURN_STATUS_RECEIVED:
		return returnEnumV1.ReturnStatusRECEIVED
	case orderv1.ReturnStatus_RETURN_STATUS_REFUNDED:
		return returnEnumV1.ReturnStatusREFUNDED
	case orderv1.ReturnStatus_RETURN_STATUS_CANCELLED:
		return returnEnumV1.ReturnStatusCANCELLED
	default:
		return returnEnumV1.ReturnStatusUNSPECIFIED
	}
}

func EnumToProtoReturnReasonCode(r returnEnumV1.ReturnReasonCode) orderv1.ReturnReasonCode {
	switch r {
	case returnEnumV1.ReturnReasonCodeWRONG_SIZE:
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_WRONG_SIZE
	case returnEnumV1.ReturnReasonCodeWRONG_ITEM:
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_WRONG_ITEM
	case returnEnumV1.ReturnReasonCodeDEFECTIVE:
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_DEFECTIVE
	case returnEnumV1.ReturnReasonCodeNOT_AS_DESCRIBED:
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_NOT_AS_DESCRIBED
	case returnEnumV1.ReturnReasonCodeDAMAGED_IN_TRANSIT:
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_DAMAGED_IN_TRANSIT
	case returnEnumV1.ReturnReasonCodeCHANGED_MIND:
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_CHANGED_MIND
	case returnEnumV1.ReturnReasonCodeOTHER:
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_OTHER
	default:
		return orderv1.ReturnReasonCode_RETURN_REASON_CODE_UNSPECIFIED
	}
}

func ProtoToEnumReturnReasonCode(r orderv1.ReturnReasonCode) returnEnumV1.ReturnReasonCode {
	switch r {
	case orderv1.ReturnReasonCode_RETURN_REASON_CODE_WRONG_SIZE:
		return returnEnumV1.ReturnReasonCodeWRONG_SIZE
	case orderv1.ReturnReasonCode_RETURN_REASON_CODE_WRONG_ITEM:
		return returnEnumV1.ReturnReasonCodeWRONG_ITEM
	case orderv1.ReturnReasonCode_RETURN_REASON_CODE_DEFECTIVE:
		return returnEnumV1.ReturnReasonCodeDEFECTIVE
	case orderv1.ReturnReasonCode_RETURN_REASON_CODE_NOT_AS_DESCRIBED:
		return returnEnumV1.ReturnReasonCodeNOT_AS_DESCRIBED
	case orderv1.ReturnReasonCode_RETURN_REASON_CODE_DAMAGED_IN_TRANSIT:
		return returnEnumV1.ReturnReasonCodeDAMAGED_IN_TRANSIT
	case orderv1.ReturnReasonCode_RETURN_REASON_CODE_CHANGED_MIND:
		return returnEnumV1.ReturnReasonCodeCHANGED_MIND
	case orderv1.ReturnReasonCode_RETURN_REASON_CODE_OTHER:
		return returnEnumV1.ReturnReasonCodeOTHER
	default:
		return returnEnumV1.ReturnReasonCodeUNSPECIFIED
	}
}

func EnumToProtoRefundMethod(m returnEnumV1.RefundMethod) orderv1.RefundMethod {
	switch m {
	case returnEnumV1.RefundMethodORIGINAL:
		return orderv1.RefundMethod_REFUND_METHOD_ORIGINAL
	case returnEnumV1.RefundMethodLOYALTY:
		return orderv1.RefundMethod_REFUND_METHOD_LOYALTY
	default:
		return orderv1.RefundMethod_REFUND_METHOD_UNSPECIFIED
	}
}

func ProtoToEnumRefundMethod(m orderv1.RefundMethod) returnEnumV1.RefundMethod {
	switch m {
	case orderv1.RefundMethod_REFUND_METHOD_ORIGINAL:
		return returnEnumV1.RefundMethodORIGINAL
	case orderv1.RefundMethod_REFUND_METHOD_LOYALTY:
		return returnEnumV1.RefundMethodLOYALTY
	default:
		return returnEnumV1.RefundMethodUNSPECIFIED
	}
}

func EnumToProtoReturnItemCondition(c returnEnumV1.ReturnItemCondition) orderv1.ReturnItemCondition {
	switch c {
	case returnEnumV1.ReturnItemConditionNEW:
		return orderv1.ReturnItemCondition_RETURN_ITEM_CONDITION_NEW
	case returnEnumV1.ReturnItemConditionUSED:
		return orderv1.ReturnItemCondition_RETURN_ITEM_CONDITION_USED
	case returnEnumV1.ReturnItemConditionDAMAGED:
		return orderv1.ReturnItemCondition_RETURN_ITEM_CONDITION_DAMAGED
	default:
		return orderv1.ReturnItemCondition_RETURN_ITEM_CONDITION_UNSPECIFIED
	}
}

func ProtoToEnumReturnItemCondition(c orderv1.ReturnItemCondition) returnEnumV1.ReturnItemCondition {
	switch c {
	case orderv1.ReturnItemCondition_RETURN_ITEM_CONDITION_NEW:
		return returnEnumV1.ReturnItemConditionNEW
	case orderv1.ReturnItemCondition_RETURN_ITEM_CONDITION_USED:
		return returnEnumV1.ReturnItemConditionUSED
	case orderv1.ReturnItemCondition_RETURN_ITEM_CONDITION_DAMAGED:
		return returnEnumV1.ReturnItemConditionDAMAGED
	default:
		return returnEnumV1.ReturnItemConditionUNSPECIFIED
	}
}

func PtrEnumToProtoReturnStatus(s *returnEnumV1.ReturnStatus) *orderv1.ReturnStatus {
	if s == nil {
		return nil
	}
	v := EnumToProtoReturnStatus(*s)
	return &v
}

func PtrProtoToEnumReturnStatus(s *orderv1.ReturnStatus) *returnEnumV1.ReturnStatus {
	if s == nil {
		return nil
	}
	v := ProtoToEnumReturnStatus(*s)
	return &v
}
