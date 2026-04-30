package v1

import orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:MapStringStringToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToMapStringString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
// goverter:extend OrderStatusStringToProto
// goverter:extend OrderStatusProtoToString
// goverter:extend OrderTypeStringToProto
// goverter:extend OrderTypeProtoToString
// goverter:extend ItemTypeProtoToString
// goverter:extend RelationTypeProtoToString
// goverter:extend EnumToProtoOrderStatus
// goverter:extend ProtoToEnumOrderStatus
// goverter:extend EnumToProtoOrderType
// goverter:extend ProtoToEnumOrderType
// goverter:extend EnumToProtoRelationType
// goverter:extend ProtoToEnumRelationType
// goverter:extend EnumToProtoItemType
// goverter:extend ProtoToEnumItemType
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:PaymentMethodStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:PaymentMethodProtoToString
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:PaymentStatusStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:PaymentStatusProtoToString
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:EnumToProtoPaymentMethod
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:ProtoToEnumPaymentMethod
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:EnumToProtoPaymentStatus
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:ProtoToEnumPaymentStatus
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/shipment/v1:ShipmentStatusStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/shipment/v1:ShipmentStatusProtoToString
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/shipment/v1:EnumToProtoShipmentStatus
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/shipment/v1:ProtoToEnumShipmentStatus
type HandlerMapper interface {
	// goverter:autoMap Body
	ToCreateOrderInput(*CreateOrderRequest) *CreateOrderInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToCreateExchangeOrderInput(*CreateExchangeOrderRequest) *CreateExchangeOrderInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToCreateReturnOrderInput(*CreateReturnOrderRequest) *CreateReturnOrderInput
	// goverter:autoMap Uri
	// goverter:autoMap Query
	ToGetOrderInput(*GetOrderRequest) *GetOrderInput
	// goverter:autoMap Uri
	// goverter:autoMap Query
	ToGetOrderRelationsByOrderIdInput(*GetOrderRelationsByOrderIdRequest) *GetOrderRelationsByOrderIdInput
	// goverter:autoMap Query
	ToListMyOrdersInput(*ListMyOrdersRequest) *ListMyOrdersInput
	// goverter:autoMap Query
	ToListOrdersInput(*ListOrdersRequest) *ListOrdersInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToUpdateOrderStatusInput(*UpdateOrderStatusRequest) *UpdateOrderStatusInput
	// goverter:autoMap Uri
	// goverter:autoMap Body
	ToCancelOrderInput(*CancelOrderRequest) *CancelOrderInput
	// goverter:autoMap Uri
	ToSoftDeleteOrderInput(*SoftDeleteOrderRequest) *SoftDeleteOrderInput
	// goverter:autoMap Uri
	ToRestoreOrderInput(*RestoreOrderRequest) *RestoreOrderInput

	ToCreateOrderResponse(*CreateOrderResult) *CreateOrderResponse
	ToCreateExchangeOrderResponse(*CreateExchangeOrderResult) *CreateExchangeOrderResponse
	ToCreateReturnOrderResponse(*CreateReturnOrderResult) *CreateReturnOrderResponse
	ToGetOrderResponse(*GetOrderResult) *GetOrderResponse
	ToGetOrderRelationsByOrderIdResponse(*GetOrderRelationsByOrderIdResult) *GetOrderRelationsByOrderIdResponse
	ToListMyOrdersResponse(*ListMyOrdersResult) *ListMyOrdersResponse
	ToListOrdersResponse(*ListOrdersResult) *ListOrdersResponse
	ToUpdateOrderStatusResponse(*UpdateOrderStatusResult) *UpdateOrderStatusResponse
	ToCancelOrderResponse(*CancelOrderResult) *CancelOrderResponse
	ToSoftDeleteOrderResponse(*SoftDeleteOrderResult) *SoftDeleteOrderResponse
	ToRestoreOrderResponse(*RestoreOrderResult) *RestoreOrderResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:MapStringStringToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToMapStringString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
// goverter:extend OrderStatusStringToProto
// goverter:extend OrderStatusProtoToString
// goverter:extend OrderTypeStringToProto
// goverter:extend OrderTypeProtoToString
// goverter:extend ItemTypeProtoToString
// goverter:extend RelationTypeProtoToString
// goverter:extend EnumToProtoOrderStatus
// goverter:extend ProtoToEnumOrderStatus
// goverter:extend EnumToProtoOrderType
// goverter:extend ProtoToEnumOrderType
// goverter:extend EnumToProtoRelationType
// goverter:extend ProtoToEnumRelationType
// goverter:extend EnumToProtoItemType
// goverter:extend ProtoToEnumItemType
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:PaymentMethodStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:PaymentMethodProtoToString
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:PaymentStatusStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:PaymentStatusProtoToString
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:EnumToProtoPaymentMethod
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:ProtoToEnumPaymentMethod
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:EnumToProtoPaymentStatus
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1:ProtoToEnumPaymentStatus
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/shipment/v1:ShipmentStatusStringToProto
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/shipment/v1:ShipmentStatusProtoToString
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/shipment/v1:EnumToProtoShipmentStatus
// goverter:extend github.com/Baocq711/be-dacn/api-gateway/internal/domains/shipment/v1:ProtoToEnumShipmentStatus
type ClientMapper interface {
	ToCreateOrderRequest(*CreateOrderInput) *orderv1.CreateOrderRequest
	ToCreateExchangeOrderRequest(*CreateExchangeOrderInput) *orderv1.CreateExchangeOrderRequest
	ToCreateReturnOrderRequest(*CreateReturnOrderInput) *orderv1.CreateReturnOrderRequest
	ToGetOrderRequest(*GetOrderInput) *orderv1.GetOrderRequest
	ToGetOrderRelationsByOrderIdRequest(*GetOrderRelationsByOrderIdInput) *orderv1.GetOrderRelationsByOrderIdRequest
	ToListMyOrdersRequest(*ListMyOrdersInput) *orderv1.ListMyOrdersRequest
	ToListOrdersRequest(*ListOrdersInput) *orderv1.ListOrdersRequest
	ToUpdateOrderStatusRequest(*UpdateOrderStatusInput) *orderv1.UpdateOrderStatusRequest
	ToCancelOrderRequest(*CancelOrderInput) *orderv1.CancelOrderRequest
	ToSoftDeleteOrderRequest(*SoftDeleteOrderInput) *orderv1.SoftDeleteOrderRequest
	ToRestoreOrderRequest(*RestoreOrderInput) *orderv1.RestoreOrderRequest

	ToCreateOrderResult(*orderv1.CreateOrderResponse) *CreateOrderResult
	ToCreateExchangeOrderResult(*orderv1.CreateExchangeOrderResponse) *CreateExchangeOrderResult
	ToCreateReturnOrderResult(*orderv1.CreateReturnOrderResponse) *CreateReturnOrderResult
	ToGetOrderResult(*orderv1.GetOrderResponse) *GetOrderResult
	ToGetOrderRelationsByOrderIdResult(*orderv1.GetOrderRelationsByOrderIdResponse) *GetOrderRelationsByOrderIdResult
	ToListMyOrdersResult(*orderv1.ListMyOrdersResponse) *ListMyOrdersResult
	ToListOrdersResult(*orderv1.ListOrdersResponse) *ListOrdersResult
	ToUpdateOrderStatusResult(*orderv1.UpdateOrderStatusResponse) *UpdateOrderStatusResult
	ToCancelOrderResult(*orderv1.CancelOrderResponse) *CancelOrderResult
	ToSoftDeleteOrderResult(*orderv1.SoftDeleteOrderResponse) *SoftDeleteOrderResult
	ToRestoreOrderResult(*orderv1.RestoreOrderResponse) *RestoreOrderResult
}
