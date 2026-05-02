package dto

import (
	orderEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/enum"
	paymentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	shipmentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type CreateOrderRequest struct {
	OrderItems      []*CreateOrderRequest_CreateOrderItem `field:"orderItems" validate:"required_without=CartId,omitempty,min=1,dive"`
	ShipmentAddress *ShipmentAddressRequest               `field:"shipmentAddress" validate:"required"`
	PaymentMethod   paymentEnumV1.PaymentMethod           `field:"paymentMethod" validate:"required,gt=0"`
	VoucherCode     *string                               `field:"voucherCode" validate:"omitempty,max=100" mod:"trim"`
	UsedPoint       *int64                                `field:"usedPoint" validate:"omitempty,gte=0"`
	Note            *string                               `field:"note" validate:"omitempty,max=500" mod:"trim"`
	CartId          *string                               `field:"cartId" validate:"required_without=OrderItems,omitempty,uuidv7" mod:"trim"`
}

type CreateOrderRequest_CreateOrderItem struct {
	VariantId string `field:"variantId" validate:"required,uuidv7" mod:"trim"`
	Quantity  int64  `field:"quantity" validate:"gte=1"`
}

type CreateExchangeOrderRequest struct {
	ParentOrderId      string                                          `field:"parentOrderId" validate:"required,uuidv7" mod:"trim"`
	Reason             string                                          `field:"reason" validate:"required,min=1,max=500" mod:"trim"`
	ExchangeOrderItems []*CreateExchangeOrderRequest_ExchangeOrderItem `field:"exchangeOrderItems" validate:"required,min=1,dive"`
	ShipmentAddress    *ShipmentAddressRequest                         `field:"shipmentAddress" validate:"required"`
	Note               *string                                         `field:"note" validate:"omitempty,max=500" mod:"trim"`
}

type CreateExchangeOrderRequest_ExchangeOrderItem struct {
	SourceOrderItemId string `field:"sourceOrderItemId" validate:"required,uuidv7" mod:"trim"`
	TargetVariantId   string `field:"targetVariantId" validate:"required,uuidv7" mod:"trim"`
	Quantity          int64  `field:"quantity" validate:"gte=1"`
}

type CreateReturnOrderRequest struct {
	ParentOrderId    string                                      `field:"parentOrderId" validate:"required,uuidv7" mod:"trim"`
	Reason           string                                      `field:"reason" validate:"required,min=1,max=500" mod:"trim"`
	ReturnOrderItems []*CreateReturnOrderRequest_ReturnOrderItem `field:"returnOrderItems" validate:"required,min=1,dive"`
	ShipmentAddress  *ShipmentAddressRequest                     `field:"shipmentAddress" validate:"required"`
	Note             *string                                     `field:"note" validate:"omitempty,max=500" mod:"trim"`
}

type CreateReturnOrderRequest_ReturnOrderItem struct {
	SourceOrderItemId string `field:"sourceOrderItemId" validate:"required,uuidv7" mod:"trim"`
	Quantity          int64  `field:"quantity" validate:"gte=1"`
}

type GetOrderRequest struct {
	OrderId        string `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	IncludeDeleted *bool  `field:"includeDeleted" validate:"omitempty"`
}

type GetOrderRelationsByOrderIdRequest struct {
	OrderId           string                 `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	PaginationRequest *dto.PaginationRequest `field:"paginationRequest"`
	OrderBy           *string                `field:"orderBy" validate:"omitempty,oneof=created_at updated_at" mod:"trim"`
}

type ListMyOrdersRequest struct {
	PaginationRequest *dto.PaginationRequest         `field:"paginationRequest"`
	OrderBy           *string                        `field:"orderBy" validate:"omitempty,oneof=created_at updated_at final_amount" mod:"trim"`
	Status            *orderEnumV1.OrderStatus       `field:"status" validate:"omitempty,gt=0"`
	OrderType         *orderEnumV1.OrderType         `field:"orderType" validate:"omitempty,gt=0"`
	PaymentMethod     *paymentEnumV1.PaymentMethod   `field:"paymentMethod" validate:"omitempty,gt=0"`
	PaymentStatus     *paymentEnumV1.PaymentStatus   `field:"paymentStatus" validate:"omitempty,gt=0"`
	ShipmentStatus    *shipmentEnumV1.ShipmentStatus `field:"shipmentStatus" validate:"omitempty,gt=0"`
}

type ListOrdersRequest struct {
	PaginationRequest *dto.PaginationRequest         `field:"paginationRequest"`
	OrderBy           *string                        `field:"orderBy" validate:"omitempty,oneof=created_at updated_at final_amount" mod:"trim"`
	Status            *orderEnumV1.OrderStatus       `field:"status" validate:"omitempty,gt=0"`
	OrderType         *orderEnumV1.OrderType         `field:"orderType" validate:"omitempty,gt=0"`
	PaymentMethod     *paymentEnumV1.PaymentMethod   `field:"paymentMethod" validate:"omitempty,gt=0"`
	PaymentStatus     *paymentEnumV1.PaymentStatus   `field:"paymentStatus" validate:"omitempty,gt=0"`
	ShipmentStatus    *shipmentEnumV1.ShipmentStatus `field:"shipmentStatus" validate:"omitempty,gt=0"`
	UserId            *string                        `field:"userId" validate:"omitempty,uuidv7" mod:"trim"`
	IncludeDeleted    *bool                          `field:"includeDeleted" validate:"omitempty"`
}

type UpdateOrderStatusRequest struct {
	OrderId string                  `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	Status  orderEnumV1.OrderStatus `field:"status" validate:"required,gt=0"`
	Reason  *string                 `field:"reason" validate:"omitempty,max=500" mod:"trim"`
}

type CancelOrderRequest struct {
	OrderId string  `field:"orderId" validate:"required,uuidv7" mod:"trim"`
	Reason  *string `field:"reason" validate:"omitempty,max=500" mod:"trim"`
}

type SoftDeleteOrderRequest struct {
	OrderId string `field:"orderId" validate:"required,uuidv7" mod:"trim"`
}

type RestoreOrderRequest struct {
	OrderId string `field:"orderId" validate:"required,uuidv7" mod:"trim"`
}

type ShipmentAddressRequest struct {
	Name         string `field:"name" validate:"required,min=1,max=255" mod:"trim"`
	Phone        string `field:"phone" validate:"required,min=8,max=20" mod:"trim"`
	ProvinceCode string `field:"provinceCode" validate:"required,max=32" mod:"trim"`
	DistrictCode string `field:"districtCode" validate:"required,max=32" mod:"trim"`
	WardCode     string `field:"wardCode" validate:"required,max=32" mod:"trim"`
	Detail       string `field:"detail" validate:"required,min=1,max=500" mod:"trim"`
}
