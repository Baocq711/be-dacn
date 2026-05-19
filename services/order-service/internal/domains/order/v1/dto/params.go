package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/enum"
	paymentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	shipmentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/google/uuid"
)

type CountMyOrdersParams struct {
	UserId         uuid.UUID
	Status         *enum.OrderStatus
	OrderType      *enum.OrderType
	PaymentMethod  *paymentEnumV1.PaymentMethod
	PaymentStatus  *paymentEnumV1.PaymentStatus
	ShipmentStatus *shipmentEnumV1.ShipmentStatus
}

type CountOrderRelationsByOrderIdParams struct {
	OrderId uuid.UUID
}

type CountOrdersParams struct {
	IncludeDeleted bool
	UserId         *uuid.UUID
	Status         *enum.OrderStatus
	OrderType      *enum.OrderType
	PaymentMethod  *paymentEnumV1.PaymentMethod
	PaymentStatus  *paymentEnumV1.PaymentStatus
	ShipmentStatus *shipmentEnumV1.ShipmentStatus
}

type CreateOrderParams struct {
	UserId             uuid.UUID
	OrderType          enum.OrderType
	TotalProductsPrice int64
	ShipmentFee        int64
	VoucherDiscount    int64
	PointDiscount      int64
	FinalAmount        int64
	ShipmentAddress    []byte
	PaymentMethod      paymentEnumV1.PaymentMethod
	Note               *string
	Reason             *string
}

type CreateOrderItemParams struct {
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
	ItemType        enum.ItemType
	LinkedItemId    *uuid.UUID
}

type CreateOrderRelationParams struct {
	SourceOrderId uuid.UUID
	TargetOrderId uuid.UUID
	Type          enum.RelationType
}

type GetOrderByIdParams struct {
	OrderId        uuid.UUID
	IncludeDeleted bool
}

type GetOrderByIdAndUserIdParams struct {
	OrderId        uuid.UUID
	UserId         uuid.UUID
	IncludeDeleted bool
}

type GetOrderItemsByOrderIdParams struct {
	OrderId uuid.UUID
}

type GetOrderRelationsByOrderIdParams struct {
	OrderId uuid.UUID
	OrderBy string
	Order   string
	Offset  int64
	Limit   int64
}

type ListMyOrdersParams struct {
	UserId         uuid.UUID
	Status         *enum.OrderStatus
	OrderType      *enum.OrderType
	PaymentMethod  *paymentEnumV1.PaymentMethod
	PaymentStatus  *paymentEnumV1.PaymentStatus
	ShipmentStatus *shipmentEnumV1.ShipmentStatus
	OrderBy        string
	Order          string
	Offset         int64
	Limit          int64
}

type ListOrdersParams struct {
	IncludeDeleted bool
	UserId         *uuid.UUID
	Status         *enum.OrderStatus
	OrderType      *enum.OrderType
	PaymentMethod  *paymentEnumV1.PaymentMethod
	PaymentStatus  *paymentEnumV1.PaymentStatus
	ShipmentStatus *shipmentEnumV1.ShipmentStatus
	OrderBy        string
	Order          string
	Offset         int64
	Limit          int64
}

type RestoreOrderByIdParams struct {
	OrderId uuid.UUID
}

type SoftDeleteOrderByIdParams struct {
	OrderId uuid.UUID
}

type UpdateOrderStatusByIdParams struct {
	Status     enum.OrderStatus
	FromStatus enum.OrderStatus
	Reason     *string
	OrderId    uuid.UUID
}

type GetOrderByIdempotencyKeyParams struct {
	UserId         uuid.UUID
	IdempotencyKey uuid.UUID
}

type SetOrderIdempotencyAndExpiryParams struct {
	OrderId        uuid.UUID
	IdempotencyKey uuid.UUID
	ExpiresAt      *time.Time
}

type CreateOrderStatusHistoryParams struct {
	OrderId    uuid.UUID
	FromStatus *enum.OrderStatus
	ToStatus   enum.OrderStatus
	Reason     *string
	ActorId    *uuid.UUID
	RequestId  *uuid.UUID
}

type ExpirePendingOrdersBeforeParams struct {
	ExpiredBefore time.Time
	Reason        *string
}

type ListOrdersStuckPendingWithPaidPaymentParams struct {
	Limit int64
}
