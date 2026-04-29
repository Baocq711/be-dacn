package dto

import (
	orderEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/enum"
	paymentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	shipmentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type CreateOrderRequest struct {
	OrderItems      []*CreateOrderRequest_CreateOrderItem
	ShipmentAddress *ShipmentAddressRequest
	PaymentMethod   paymentEnumV1.PaymentMethod
	VoucherCode     *string
	UsedPoint       *int64
	Note            *string
	CartId          *string
}

type CreateOrderRequest_CreateOrderItem struct {
	ProductId string
	VariantId string
	Quantity  int64
}

type CreateExchangeOrderRequest struct {
	ParentOrderId      string
	Reason             string
	ExchangeOrderItems []*CreateExchangeOrderRequest_ExchangeOrderItem
	ShipmentAddress    *ShipmentAddressRequest
	Note               *string
}

type CreateExchangeOrderRequest_ExchangeOrderItem struct {
	SourceOrderItemId string
	TargetVariantId   string
	Quantity          int64
}

type CreateReturnOrderRequest struct {
	ParentOrderId    string
	Reason           string
	ReturnOrderItems []*CreateReturnOrderRequest_ReturnOrderItem
	ShipmentAddress  *ShipmentAddressRequest
	Note             *string
}

type CreateReturnOrderRequest_ReturnOrderItem struct {
	SourceOrderItemId string
	Quantity          int64
}

type GetOrderRequest struct {
	OrderId        string
	IncludeDeleted *bool
}

type GetOrderRelationsByOrderIdRequest struct {
	OrderId           string
	PaginationRequest *dto.PaginationRequest
	OrderBy           *string
}

type ListMyOrdersRequest struct {
	PaginationRequest *dto.PaginationRequest
	OrderBy           *string
	Status            *orderEnumV1.OrderStatus
	OrderType         *orderEnumV1.OrderType
	PaymentMethod     *paymentEnumV1.PaymentMethod
	PaymentStatus     *paymentEnumV1.PaymentStatus
	ShipmentStatus    *shipmentEnumV1.ShipmentStatus
}

type ListOrdersRequest struct {
	PaginationRequest *dto.PaginationRequest
	OrderBy           *string
	Status            *orderEnumV1.OrderStatus
	OrderType         *orderEnumV1.OrderType
	PaymentMethod     *paymentEnumV1.PaymentMethod
	PaymentStatus     *paymentEnumV1.PaymentStatus
	ShipmentStatus    *shipmentEnumV1.ShipmentStatus
	UserId            *string
	IncludeDeleted    *bool
}

type UpdateOrderStatusRequest struct {
	OrderId string
	Status  orderEnumV1.OrderStatus
	Reason  *string
}

type CancelOrderRequest struct {
	OrderId string
	Reason  *string
}

type SoftDeleteOrderRequest struct {
	OrderId string
}

type RestoreOrderRequest struct {
	OrderId string
}

type ShipmentAddressRequest struct {
	Name         string
	Phone        string
	ProvinceCode string
	DistrictCode string
	WardCode     string
	Detail       string
}
