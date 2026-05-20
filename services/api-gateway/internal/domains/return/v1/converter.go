package v1

import (
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
)

func StatusToProto(s string) orderv1.ReturnStatus {
	switch s {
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

func StatusFromProto(s orderv1.ReturnStatus) string {
	switch s {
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

func ReasonCodeToProto(s string) orderv1.ReturnReasonCode {
	switch s {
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

func ReasonCodeFromProto(s orderv1.ReturnReasonCode) string {
	switch s {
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

func RefundMethodToProto(s string) orderv1.RefundMethod {
	switch s {
	case "original":
		return orderv1.RefundMethod_REFUND_METHOD_ORIGINAL
	case "loyalty":
		return orderv1.RefundMethod_REFUND_METHOD_LOYALTY
	default:
		return orderv1.RefundMethod_REFUND_METHOD_UNSPECIFIED
	}
}

func RefundMethodFromProto(s orderv1.RefundMethod) string {
	switch s {
	case orderv1.RefundMethod_REFUND_METHOD_ORIGINAL:
		return "original"
	case orderv1.RefundMethod_REFUND_METHOD_LOYALTY:
		return "loyalty"
	default:
		return "unspecified"
	}
}

func ItemConditionToProto(s string) orderv1.ReturnItemCondition {
	switch s {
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

func ItemConditionFromProto(s orderv1.ReturnItemCondition) string {
	switch s {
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

func ReturnRequestFromProto(r *orderv1.ReturnRequest) *ReturnRequest {
	if r == nil {
		return nil
	}
	out := &ReturnRequest{
		ReturnRequestId: r.GetReturnRequestId(),
		OrderId:         r.GetOrderId(),
		UserId:          r.GetUserId(),
		Status:          StatusFromProto(r.GetStatus()),
		ReasonCode:      ReasonCodeFromProto(r.GetReasonCode()),
		Photos:          r.GetPhotos(),
		RefundMethod:    RefundMethodFromProto(r.GetRefundMethod()),
		RefundAmount:    r.GetRefundAmount(),
	}
	if r.ReasonText != nil {
		v := r.GetReasonText()
		out.ReasonText = &v
	}
	if r.AdminNote != nil {
		v := r.GetAdminNote()
		out.AdminNote = &v
	}
	if r.GetCreatedAt() != nil {
		out.CreatedAt = r.GetCreatedAt().AsTime()
	}
	if r.GetUpdatedAt() != nil {
		out.UpdatedAt = r.GetUpdatedAt().AsTime()
	}
	return out
}

func ReturnRequestItemFromProto(r *orderv1.ReturnRequestItem) *ReturnRequestItem {
	if r == nil {
		return nil
	}
	out := &ReturnRequestItem{
		ReturnRequestItemId: r.GetReturnRequestItemId(),
		ReturnRequestId:     r.GetReturnRequestId(),
		OrderItemId:         r.GetOrderItemId(),
		Quantity:            r.GetQuantity(),
		ItemCondition:       ItemConditionFromProto(r.GetItemCondition()),
		ProductId:           r.GetProductId(),
		VariantId:           r.GetVariantId(),
		ProductName:         r.GetProductName(),
		Sku:                 r.GetSku(),
		ItemImages:          r.GetItemImages(),
		FinalPrice:          r.GetFinalPrice(),
		PurchasedQuantity:   r.GetPurchasedQuantity(),
	}
	if r.GetCreatedAt() != nil {
		out.CreatedAt = r.GetCreatedAt().AsTime()
	}
	return out
}

func ReturnRequestToResponse(r *ReturnRequest) *ReturnRequestResponse {
	if r == nil {
		return nil
	}
	return &ReturnRequestResponse{
		ReturnRequestId: r.ReturnRequestId,
		OrderId:         r.OrderId,
		UserId:          r.UserId,
		Status:          r.Status,
		ReasonCode:      r.ReasonCode,
		ReasonText:      r.ReasonText,
		Photos:          r.Photos,
		AdminNote:       r.AdminNote,
		RefundMethod:    r.RefundMethod,
		RefundAmount:    r.RefundAmount,
		CreatedAt:       r.CreatedAt,
		UpdatedAt:       r.UpdatedAt,
	}
}

func ReturnRequestItemToResponse(r *ReturnRequestItem) *ReturnRequestItemResponse {
	if r == nil {
		return nil
	}
	return &ReturnRequestItemResponse{
		ReturnRequestItemId: r.ReturnRequestItemId,
		ReturnRequestId:     r.ReturnRequestId,
		OrderItemId:         r.OrderItemId,
		Quantity:            r.Quantity,
		ItemCondition:       r.ItemCondition,
		CreatedAt:           r.CreatedAt,
		ProductId:           r.ProductId,
		VariantId:           r.VariantId,
		ProductName:         r.ProductName,
		Sku:                 r.Sku,
		ItemImages:          r.ItemImages,
		FinalPrice:          r.FinalPrice,
		PurchasedQuantity:   r.PurchasedQuantity,
	}
}
