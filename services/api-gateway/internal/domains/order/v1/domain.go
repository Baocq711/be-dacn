package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/api-gateway/internal/domains/order/v1/enum"
	paymentV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1"
	paymentEnumV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/payment/v1/enum"
	shipmentV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/shipment/v1"
	shipmentEnumV1 "github.com/Baocq711/be-dacn/api-gateway/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ShipmentAddressInput struct {
	Name         string
	Phone        string
	ProvinceCode string
	DistrictCode string
	WardCode     string
	Detail       string
}

type CreateOrderItemInput struct {
	ProductId string
	VariantId string
	Quantity  int64
}

type CreateOrderInput struct {
	OrderItems      []*CreateOrderItemInput
	ShipmentAddress *ShipmentAddressInput
	PaymentMethod   paymentEnumV1.PaymentMethod
	VoucherCode     *string
	UsedPoint       *int64
	Note            *string
	CartId          *string
}

type ExchangeOrderItemInput struct {
	SourceOrderItemId string
	TargetVariantId   string
	Quantity          int64
}

type CreateExchangeOrderInput struct {
	ParentOrderId      string
	Reason             string
	ExchangeOrderItems []*ExchangeOrderItemInput
	ShipmentAddress    *ShipmentAddressInput
	Note               *string
}

type ReturnOrderItemInput struct {
	SourceOrderItemId string
	Quantity          int64
}

type CreateReturnOrderInput struct {
	ParentOrderId    string
	Reason           string
	ReturnOrderItems []*ReturnOrderItemInput
	ShipmentAddress  *ShipmentAddressInput
	Note             *string
}

type GetOrderInput struct {
	OrderId        string
	IncludeDeleted *bool
}

type GetOrderRelationsByOrderIdInput struct {
	OrderId string
	*dto.PaginationRequest
	OrderBy *string
}

type ListMyOrdersInput struct {
	*dto.PaginationRequest
	OrderBy        *string
	Status         *enum.OrderStatus
	OrderType      *enum.OrderType
	PaymentMethod  *paymentEnumV1.PaymentMethod
	PaymentStatus  *paymentEnumV1.PaymentStatus
	ShipmentStatus *shipmentEnumV1.ShipmentStatus
}

type ListOrdersInput struct {
	*dto.PaginationRequest
	OrderBy        *string
	Status         *enum.OrderStatus
	OrderType      *enum.OrderType
	PaymentMethod  *paymentEnumV1.PaymentMethod
	PaymentStatus  *paymentEnumV1.PaymentStatus
	ShipmentStatus *shipmentEnumV1.ShipmentStatus
	UserId         *string
	IncludeDeleted *bool
}

type UpdateOrderStatusInput struct {
	OrderId string
	Status  enum.OrderStatus
	Reason  *string
}

type CancelOrderInput struct {
	OrderId string
	Reason  *string
}

type SoftDeleteOrderInput struct {
	OrderId string
}

type RestoreOrderInput struct {
	OrderId string
}

type CreateOrderResult struct {
	OrderDetail *OrderDetail
}

type CreateExchangeOrderResult struct {
	OrderDetail *OrderDetail
}

type CreateReturnOrderResult struct {
	OrderDetail *OrderDetail
}

type GetOrderResult struct {
	OrderDetail *OrderDetail
}

type GetOrderRelationsByOrderIdResult struct {
	PaginationResponse *dto.PaginationResponse
	Relations          []*OrderRelation
}

type ListMyOrdersResult struct {
	PaginationResponse *dto.PaginationResponse
	Orders             []*Order
}

type ListOrdersResult struct {
	PaginationResponse *dto.PaginationResponse
	Orders             []*Order
}

type UpdateOrderStatusResult struct {
	Order *Order
}

type CancelOrderResult struct {
	Order *Order
}

type SoftDeleteOrderResult struct {
	Order *Order
}

type RestoreOrderResult struct {
	Order *Order
}

type OrderDetail struct {
	Order      *Order
	OrderItems []*OrderItem
	Relations  []*OrderRelation
	Payment    *paymentV1.PaymentResult
	Shipment   *shipmentV1.ShipmentResult
}

type Order struct {
	OrderId            string
	UserId             string
	Status             enum.OrderStatus
	OrderType          enum.OrderType
	TotalProductsPrice int64
	ShipmentFee        int64
	VoucherDiscount    int64
	PointDiscount      int64
	FinalAmount        int64
	ShipmentAddress    *ShipmentAddressRessult
	PaymentMethod      paymentEnumV1.PaymentMethod
	Note               *string
	Reason             *string
	CreatedAt          *time.Time
	UpdatedAt          *time.Time
	DeletedAt          *time.Time
}

type OrderItem struct {
	OrderItemId     string
	OrderId         string
	ProductId       string
	VariantId       string
	ProductName     string
	Sku             string
	Images          []string
	OriginalPrice   int64
	AppliedDiscount int64
	FinalPrice      int64
	Quantity        int64
	ItemType        enum.ItemType
	LinkedItemId    *string
	CreatedAt       *time.Time
}

type OrderRelation struct {
	RelationId    string
	SourceOrderId string
	TargetOrderId string
	Type          enum.RelationType
	CreatedAt     *time.Time
}

type ShipmentAddressRessult struct {
	Name         string
	Phone        string
	ProvinceCode string
	DistrictCode string
	WardCode     string
	Detail       string
}
