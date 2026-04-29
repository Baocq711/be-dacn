package dto

import (
	orderEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/enum"
	paymentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	shipmentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type CreateOrderRequest struct {
	OrderItems      []*CreateOrderRequest_CreateOrderItem `field:"orderItems"`
	ShipmentAddress *ShipmentAddressRequest               `field:"shipmentAddress"`
	PaymentMethod   paymentEnumV1.PaymentMethod           `field:"paymentMethod"`
	VoucherCode     *string                               `field:"voucherCode"`
	UsedPoint       *int64                                `field:"usedPoint"`
	Note            *string                               `field:"note"`
	CartId          *string                               `field:"cartId"`
}

type CreateOrderRequest_CreateOrderItem struct {
	ProductId string `field:"productId"`
	VariantId string `field:"variantId"`
	Quantity  int64  `field:"quantity"`
}

type CreateExchangeOrderRequest struct {
	ParentOrderId      string                                          `field:"parentOrderId"`
	Reason             string                                          `field:"reason"`
	ExchangeOrderItems []*CreateExchangeOrderRequest_ExchangeOrderItem `field:"exchangeOrderItems"`
	ShipmentAddress    *ShipmentAddressRequest                         `field:"shipmentAddress"`
	Note               *string                                         `field:"note"`
}

type CreateExchangeOrderRequest_ExchangeOrderItem struct {
	SourceOrderItemId string `field:"sourceOrderItemId"`
	TargetVariantId   string `field:"targetVariantId"`
	Quantity          int64  `field:"quantity"`
}

type CreateReturnOrderRequest struct {
	ParentOrderId    string                                      `field:"parentOrderId"`
	Reason           string                                      `field:"reason"`
	ReturnOrderItems []*CreateReturnOrderRequest_ReturnOrderItem `field:"returnOrderItems"`
	ShipmentAddress  *ShipmentAddressRequest                     `field:"shipmentAddress"`
	Note             *string                                     `field:"note"`
}

type CreateReturnOrderRequest_ReturnOrderItem struct {
	SourceOrderItemId string `field:"sourceOrderItemId"`
	Quantity          int64  `field:"quantity"`
}

type GetOrderRequest struct {
	OrderId        string `field:"orderId"`
	IncludeDeleted *bool  `field:"includeDeleted"`
}

type GetOrderRelationsByOrderIdRequest struct {
	OrderId           string                 `field:"orderId"`
	PaginationRequest *dto.PaginationRequest `field:"paginationRequest"`
	OrderBy           *string                `field:"orderBy"`
}

type ListMyOrdersRequest struct {
	PaginationRequest *dto.PaginationRequest         `field:"paginationRequest"`
	OrderBy           *string                        `field:"orderBy"`
	Status            *orderEnumV1.OrderStatus       `field:"status"`
	OrderType         *orderEnumV1.OrderType         `field:"orderType"`
	PaymentMethod     *paymentEnumV1.PaymentMethod   `field:"paymentMethod"`
	PaymentStatus     *paymentEnumV1.PaymentStatus   `field:"paymentStatus"`
	ShipmentStatus    *shipmentEnumV1.ShipmentStatus `field:"shipmentStatus"`
}

type ListOrdersRequest struct {
	PaginationRequest *dto.PaginationRequest         `field:"paginationRequest"`
	OrderBy           *string                        `field:"orderBy"`
	Status            *orderEnumV1.OrderStatus       `field:"status"`
	OrderType         *orderEnumV1.OrderType         `field:"orderType"`
	PaymentMethod     *paymentEnumV1.PaymentMethod   `field:"paymentMethod"`
	PaymentStatus     *paymentEnumV1.PaymentStatus   `field:"paymentStatus"`
	ShipmentStatus    *shipmentEnumV1.ShipmentStatus `field:"shipmentStatus"`
	UserId            *string                        `field:"userId"`
	IncludeDeleted    *bool                          `field:"includeDeleted"`
}

type UpdateOrderStatusRequest struct {
	OrderId string                  `field:"orderId"`
	Status  orderEnumV1.OrderStatus `field:"status"`
	Reason  *string                 `field:"reason"`
}

type CancelOrderRequest struct {
	OrderId string  `field:"orderId"`
	Reason  *string `field:"reason"`
}

type SoftDeleteOrderRequest struct {
	OrderId string `field:"orderId"`
}

type RestoreOrderRequest struct {
	OrderId string `field:"orderId"`
}

type ShipmentAddressRequest struct {
	Name         string `field:"name"`
	Phone        string `field:"phone"`
	ProvinceCode string `field:"provinceCode"`
	DistrictCode string `field:"districtCode"`
	WardCode     string `field:"wardCode"`
	Detail       string `field:"detail"`
}
