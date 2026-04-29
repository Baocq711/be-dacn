package dto

import (
	orderEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/enum"
	paymentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	shipmentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	uuid "github.com/google/uuid"
)

type CreateOrderInput struct {
	OrderItems      []*CreateOrderInput_CreateOrderItem
	ShipmentAddress *ShipmentAddressInput
	PaymentMethod   paymentEnumV1.PaymentMethod
	VoucherCode     *string
	UsedPoint       *int64
	Note            *string
	CartId          *uuid.UUID
}

type CreateOrderInput_CreateOrderItem struct {
	ProductId uuid.UUID
	VariantId uuid.UUID
	Quantity  int64
}

type CreateExchangeOrderInput struct {
	ParentOrderId      uuid.UUID
	Reason             string
	ExchangeOrderItems []*CreateExchangeOrderInput_ExchangeOrderItem
	ShipmentAddress    *ShipmentAddressInput
	Note               *string
}

type CreateExchangeOrderInput_ExchangeOrderItem struct {
	SourceOrderItemId uuid.UUID
	TargetVariantId   uuid.UUID
	Quantity          int64
}

type CreateReturnOrderInput struct {
	ParentOrderId    uuid.UUID
	Reason           string
	ReturnOrderItems []*CreateReturnOrderInput_ReturnOrderItem
	ShipmentAddress  *ShipmentAddressInput
	Note             *string
}

type CreateReturnOrderInput_ReturnOrderItem struct {
	SourceOrderItemId uuid.UUID
	Quantity          int64
}

type GetOrderInput struct {
	OrderId        uuid.UUID
	IncludeDeleted *bool
}

type GetOrderRelationsByOrderIdInput struct {
	OrderId           uuid.UUID
	PaginationRequest *dto.PaginationRequest
	OrderBy           *string
}

type ListMyOrdersInput struct {
	PaginationRequest *dto.PaginationRequest
	OrderBy           *string
	Status            *orderEnumV1.OrderStatus
	OrderType         *orderEnumV1.OrderType
	PaymentMethod     *paymentEnumV1.PaymentMethod
	PaymentStatus     *paymentEnumV1.PaymentStatus
	ShipmentStatus    *shipmentEnumV1.ShipmentStatus
}

type ListOrdersInput struct {
	PaginationRequest *dto.PaginationRequest
	OrderBy           *string
	Status            *orderEnumV1.OrderStatus
	OrderType         *orderEnumV1.OrderType
	PaymentMethod     *paymentEnumV1.PaymentMethod
	PaymentStatus     *paymentEnumV1.PaymentStatus
	ShipmentStatus    *shipmentEnumV1.ShipmentStatus
	UserId            *uuid.UUID
	IncludeDeleted    *bool
}

type UpdateOrderStatusInput struct {
	OrderId uuid.UUID
	Status  orderEnumV1.OrderStatus
	Reason  *string
}

type CancelOrderInput struct {
	OrderId uuid.UUID
	Reason  *string
}

type SoftDeleteOrderInput struct {
	OrderId uuid.UUID
}

type RestoreOrderInput struct {
	OrderId uuid.UUID
}

type ShipmentAddressInput struct {
	Name         string
	Phone        string
	ProvinceCode string
	DistrictCode string
	WardCode     string
	Detail       string
}
