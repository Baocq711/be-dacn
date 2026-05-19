package dto

import (
	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
)

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationResponse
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
// goverter:extend EnumToProtoOrderStatus
// goverter:extend ProtoToEnumOrderStatus
// goverter:extend EnumToProtoOrderType
// goverter:extend ProtoToEnumOrderType
// goverter:extend EnumToProtoRelationType
// goverter:extend ProtoToEnumRelationType
// goverter:extend EnumToProtoItemType
// goverter:extend ProtoToEnumItemType
// goverter:extend github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto:EnumToProtoPaymentMethod
// goverter:extend github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto:ProtoToEnumPaymentMethod
// goverter:extend github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto:EnumToProtoPaymentStatus
// goverter:extend github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto:ProtoToEnumPaymentStatus
// goverter:extend github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/dto:EnumToProtoShipmentStatus
// goverter:extend github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/dto:ProtoToEnumShipmentStatus
type HandlerMapper interface {
	ToCreateOrderRequest(*orderv1.CreateOrderRequest) *CreateOrderRequest
	ToCreateExchangeOrderRequest(*orderv1.CreateExchangeOrderRequest) *CreateExchangeOrderRequest
	ToCreateReturnOrderRequest(*orderv1.CreateReturnOrderRequest) *CreateReturnOrderRequest
	ToGetOrderRequest(*orderv1.GetOrderRequest) *GetOrderRequest
	ToGetOrderRelationsByOrderIdRequest(*orderv1.GetOrderRelationsByOrderIdRequest) *GetOrderRelationsByOrderIdRequest
	ToListMyOrdersRequest(*orderv1.ListMyOrdersRequest) *ListMyOrdersRequest
	ToListOrdersRequest(*orderv1.ListOrdersRequest) *ListOrdersRequest
	ToUpdateOrderStatusRequest(*orderv1.UpdateOrderStatusRequest) *UpdateOrderStatusRequest
	ToCancelOrderRequest(*orderv1.CancelOrderRequest) *CancelOrderRequest
	ToSoftDeleteOrderRequest(*orderv1.SoftDeleteOrderRequest) *SoftDeleteOrderRequest
	ToRestoreOrderRequest(*orderv1.RestoreOrderRequest) *RestoreOrderRequest

	ToCreateOrderInput(*CreateOrderRequest) *CreateOrderInput
	ToCreateExchangeOrderInput(*CreateExchangeOrderRequest) *CreateExchangeOrderInput
	ToCreateReturnOrderInput(*CreateReturnOrderRequest) *CreateReturnOrderInput
	ToGetOrderInput(*GetOrderRequest) *GetOrderInput
	ToGetOrderRelationsByOrderIdInput(*GetOrderRelationsByOrderIdRequest) *GetOrderRelationsByOrderIdInput
	ToListMyOrdersInput(*ListMyOrdersRequest) *ListMyOrdersInput
	ToListOrdersInput(*ListOrdersRequest) *ListOrdersInput
	ToUpdateOrderStatusInput(*UpdateOrderStatusRequest) *UpdateOrderStatusInput
	ToCancelOrderInput(*CancelOrderRequest) *CancelOrderInput
	ToSoftDeleteOrderInput(*SoftDeleteOrderRequest) *SoftDeleteOrderInput
	ToRestoreOrderInput(*RestoreOrderRequest) *RestoreOrderInput

	ToCreateOrderResponse(*CreateOrderResponse) *orderv1.CreateOrderResponse
	ToCreateExchangeOrderResponse(*CreateExchangeOrderResponse) *orderv1.CreateExchangeOrderResponse
	ToCreateReturnOrderResponse(*CreateReturnOrderResponse) *orderv1.CreateReturnOrderResponse
	ToGetOrderResponse(*GetOrderResponse) *orderv1.GetOrderResponse
	ToGetOrderRelationsByOrderIdResponse(*GetOrderRelationsByOrderIdResponse) *orderv1.GetOrderRelationsByOrderIdResponse
	ToListMyOrdersResponse(*ListMyOrdersResponse) *orderv1.ListMyOrdersResponse
	ToListOrdersResponse(*ListOrdersResponse) *orderv1.ListOrdersResponse
	ToUpdateOrderStatusResponse(*UpdateOrderStatusResponse) *orderv1.UpdateOrderStatusResponse
	ToCancelOrderResponse(*CancelOrderResponse) *orderv1.CancelOrderResponse
	ToSoftDeleteOrderResponse(*SoftDeleteOrderResponse) *orderv1.SoftDeleteOrderResponse
	ToRestoreOrderResponse(*RestoreOrderResponse) *orderv1.RestoreOrderResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationResponse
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
type RepositoryMapper interface {
	ToCountMyOrdersParams(*CountMyOrdersParams) *sqlc.CountMyOrdersParams
	ToCountOrderRelationsByOrderIdParams(*CountOrderRelationsByOrderIdParams) *sqlc.CountOrderRelationsByOrderIdParams
	ToCountOrdersParams(*CountOrdersParams) *sqlc.CountOrdersParams
	ToCreateOrderParams(*CreateOrderParams) *sqlc.CreateOrderParams
	ToCreateOrderItemParams(*CreateOrderItemParams) *sqlc.CreateOrderItemParams
	ToCreateOrderRelationParams(*CreateOrderRelationParams) *sqlc.CreateOrderRelationParams
	ToGetOrderByIdParams(*GetOrderByIdParams) *sqlc.GetOrderByIdParams
	ToGetOrderByIdAndUserIdParams(*GetOrderByIdAndUserIdParams) *sqlc.GetOrderByIdAndUserIdParams
	ToGetOrderItemsByOrderIdParams(*GetOrderItemsByOrderIdParams) *sqlc.GetOrderItemsByOrderIdParams
	ToGetOrderRelationsByOrderIdParams(*GetOrderRelationsByOrderIdParams) *sqlc.GetOrderRelationsByOrderIdParams
	ToListMyOrdersParams(*ListMyOrdersParams) *sqlc.ListMyOrdersParams
	ToListOrdersParams(*ListOrdersParams) *sqlc.ListOrdersParams
	ToRestoreOrderByIdParams(*RestoreOrderByIdParams) *sqlc.RestoreOrderByIdParams
	ToSoftDeleteOrderByIdParams(*SoftDeleteOrderByIdParams) *sqlc.SoftDeleteOrderByIdParams
	ToUpdateOrderStatusByIdParams(*UpdateOrderStatusByIdParams) *sqlc.UpdateOrderStatusByIdParams
	ToGetOrderByIdempotencyKeyParams(*GetOrderByIdempotencyKeyParams) *sqlc.GetOrderByIdempotencyKeyParams
	ToSetOrderIdempotencyAndExpiryParams(*SetOrderIdempotencyAndExpiryParams) *sqlc.SetOrderIdempotencyAndExpiryParams
	ToCreateOrderStatusHistoryParams(*CreateOrderStatusHistoryParams) *sqlc.CreateOrderStatusHistoryParams
	ToListOrdersStuckPendingWithPaidPaymentParams(*ListOrdersStuckPendingWithPaidPaymentParams) *sqlc.ListOrdersStuckPendingWithPaidPaymentParams
	ToListPendingOrdersExpiredBeforeParams(*ListPendingOrdersExpiredBeforeParams) *sqlc.ListPendingOrdersExpiredBeforeParams

	ToCreateOrderResult(*sqlc.CreateOrderRow) *CreateOrderResult
	ToCreateOrderItemResult(*sqlc.CreateOrderItemRow) *CreateOrderItemResult
	ToCreateOrderRelationResult(*sqlc.CreateOrderRelationRow) *CreateOrderRelationResult
	ToGetOrderByIdResult(*sqlc.GetOrderByIdRow) *GetOrderByIdResult
	ToGetOrderByIdAndUserIdResult(*sqlc.GetOrderByIdAndUserIdRow) *GetOrderByIdAndUserIdResult
	ToGetOrderItemsByOrderIdResult([]*sqlc.GetOrderItemsByOrderIdRow) []*GetOrderItemsByOrderIdResult
	ToGetOrderRelationsByOrderIdResult([]*sqlc.GetOrderRelationsByOrderIdRow) []*GetOrderRelationsByOrderIdResult
	ToListMyOrdersResult([]*sqlc.ListMyOrdersRow) []*ListMyOrdersResult
	ToListOrdersResult([]*sqlc.ListOrdersRow) []*ListOrdersResult
	ToRestoreOrderByIdResult(*sqlc.RestoreOrderByIdRow) *RestoreOrderByIdResult
	ToSoftDeleteOrderByIdResult(*sqlc.SoftDeleteOrderByIdRow) *SoftDeleteOrderByIdResult
	ToUpdateOrderStatusByIdResult(*sqlc.UpdateOrderStatusByIdRow) *UpdateOrderStatusByIdResult
	ToGetOrderByIdResultFromIdempotency(*sqlc.GetOrderByIdempotencyKeyRow) *GetOrderByIdResult
	ToListOrdersStuckPendingWithPaidPaymentResult([]*sqlc.ListOrdersStuckPendingWithPaidPaymentRow) []*ListOrdersStuckPendingWithPaidPaymentResult
	ToListPendingOrdersExpiredBeforeResult([]*sqlc.ListPendingOrdersExpiredBeforeRow) []*ListPendingOrdersExpiredBeforeResult
}
