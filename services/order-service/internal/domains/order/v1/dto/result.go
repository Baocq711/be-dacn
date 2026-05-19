package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/enum"
	paymentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	"github.com/google/uuid"
)

type CreateOrderResult struct {
	OrderId            uuid.UUID
	UserId             uuid.UUID
	Status             enum.OrderStatus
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
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time
}

type CreateOrderItemResult struct {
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
	ItemType        enum.ItemType
	LinkedItemId    *uuid.UUID
	CreatedAt       time.Time
}

type CreateOrderRelationResult struct {
	RelationId    uuid.UUID
	SourceOrderId uuid.UUID
	TargetOrderId uuid.UUID
	Type          enum.RelationType
	CreatedAt     time.Time
}

type GetOrderByIdResult struct {
	OrderId            uuid.UUID
	UserId             uuid.UUID
	Status             enum.OrderStatus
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
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time
}

type GetOrderByIdAndUserIdResult struct {
	OrderId            uuid.UUID
	UserId             uuid.UUID
	Status             enum.OrderStatus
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
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time
}

type GetOrderItemsByOrderIdResult struct {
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
	ItemType        enum.ItemType
	LinkedItemId    *uuid.UUID
	CreatedAt       time.Time
}

type GetOrderRelationsByOrderIdResult struct {
	RelationId    uuid.UUID
	SourceOrderId uuid.UUID
	TargetOrderId uuid.UUID
	Type          enum.RelationType
	CreatedAt     time.Time
}

type ListMyOrdersResult struct {
	OrderId            uuid.UUID
	UserId             uuid.UUID
	Status             enum.OrderStatus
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
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time
}

type ListOrdersResult struct {
	OrderId            uuid.UUID
	UserId             uuid.UUID
	Status             enum.OrderStatus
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
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time
}

type RestoreOrderByIdResult struct {
	OrderId            uuid.UUID
	UserId             uuid.UUID
	Status             enum.OrderStatus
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
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time
}

type SoftDeleteOrderByIdResult struct {
	OrderId            uuid.UUID
	UserId             uuid.UUID
	Status             enum.OrderStatus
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
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time
}

type UpdateOrderStatusByIdResult struct {
	OrderId            uuid.UUID
	UserId             uuid.UUID
	Status             enum.OrderStatus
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
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          *time.Time
}

type ListOrdersStuckPendingWithPaidPaymentResult struct {
	OrderId     uuid.UUID
	UserId      uuid.UUID
	OrderStatus enum.OrderStatus
}

type ListPendingOrdersExpiredBeforeResult struct {
	OrderId     uuid.UUID
	UserId      uuid.UUID
	OrderStatus enum.OrderStatus
}
