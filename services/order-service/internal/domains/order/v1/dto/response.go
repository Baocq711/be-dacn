package dto

import (
	"time"

	orderEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/enum"
	paymentDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto"
	paymentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	shipmentDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	uuid "github.com/google/uuid"
)

type CreateOrderResponse struct {
	OrderDetail *OrderDetailResponse
}

type CreateExchangeOrderResponse struct {
	OrderDetail *OrderDetailResponse
}

type CreateReturnOrderResponse struct {
	OrderDetail *OrderDetailResponse
}

type GetOrderResponse struct {
	OrderDetail *OrderDetailResponse
}

type GetOrderRelationsByOrderIdResponse struct {
	PaginationResponse *dto.PaginationResponse
	Relations          []*OrderRelationResponse
}

type ListMyOrdersResponse struct {
	PaginationResponse *dto.PaginationResponse
	Orders             []*OrderResponse
}

type ListOrdersResponse struct {
	PaginationResponse *dto.PaginationResponse
	Orders             []*OrderResponse
}

type UpdateOrderStatusResponse struct {
	Order *OrderResponse
}

type CancelOrderResponse struct {
	Order *OrderResponse
}

type SoftDeleteOrderResponse struct {
	Order *OrderResponse
}

type RestoreOrderResponse struct {
	Order *OrderResponse
}

type OrderResponse struct {
	OrderId            uuid.UUID
	UserId             uuid.UUID
	Status             orderEnumV1.OrderStatus
	OrderType          orderEnumV1.OrderType
	TotalProductsPrice int64
	ShipmentFee        int64
	VoucherDiscount    int64
	PointDiscount      int64
	FinalAmount        int64
	ShipmentAddress    *ShipmentAddressRequest
	PaymentMethod      paymentEnumV1.PaymentMethod
	Note               *string
	Reason             *string
	CreatedAt          *time.Time
	UpdatedAt          *time.Time
	DeletedAt          *time.Time
}

type OrderDetailResponse struct {
	Order      *OrderResponse
	OrderItems []*OrderItemResponse
	Relations  []*OrderRelationResponse
	Payment    *paymentDtoV1.PaymentResponse
	Shipment   *shipmentDtoV1.ShipmentResponse
}

type OrderRelationResponse struct {
	RelationId    uuid.UUID
	SourceOrderId uuid.UUID
	TargetOrderId uuid.UUID
	Type          orderEnumV1.RelationType
	CreatedAt     *time.Time
}

type OrderItemResponse struct {
	OrderItemId     uuid.UUID
	OrderId         uuid.UUID
	ProductId       uuid.UUID
	VariantId       uuid.UUID
	ProductName     string
	Sku             string
	Images          []string
	OriginalPrice   int64
	AppliedDiscount int64
	FinalPrice      int64
	Quantity        int64
	ItemType        orderEnumV1.ItemType
	LinkedItemId    *uuid.UUID
	CreatedAt       *time.Time
}
