package v1

import (
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

type ShipmentAddressResponse struct {
	Name         string `json:"name"`
	Phone        string `json:"phone"`
	ProvinceCode string `json:"provinceCode"`
	DistrictCode string `json:"districtCode"`
	WardCode     string `json:"wardCode"`
	Detail       string `json:"detail"`
}

type OrderResponse struct {
	OrderId            string                   `json:"orderId"`
	UserId             string                   `json:"userId"`
	Status             string                   `json:"status"`
	OrderType          string                   `json:"orderType"`
	TotalProductsPrice int64                    `json:"totalProductsPrice"`
	ShipmentFee        int64                    `json:"shipmentFee"`
	VoucherDiscount    int64                    `json:"voucherDiscount"`
	PointDiscount      int64                    `json:"pointDiscount"`
	FinalAmount        int64                    `json:"finalAmount"`
	ShipmentAddress    *ShipmentAddressResponse `json:"shipmentAddress"`
	PaymentMethod      string                   `json:"paymentMethod"`
	Note               *string                  `json:"note,omitempty"`
	Reason             *string                  `json:"reason,omitempty"`
	CreatedAt          *time.Time               `json:"createdAt,omitempty"`
	UpdatedAt          *time.Time               `json:"updatedAt,omitempty"`
	DeletedAt          *time.Time               `json:"deletedAt,omitempty"`
}

type OrderItemResponse struct {
	OrderItemId     string     `json:"orderItemId"`
	OrderId         string     `json:"orderId"`
	ProductId       string     `json:"productId"`
	VariantId       string     `json:"variantId"`
	ProductName     string     `json:"productName"`
	Sku             string     `json:"sku"`
	Images          []string   `json:"images"`
	OriginalPrice   int64      `json:"originalPrice"`
	AppliedDiscount int64      `json:"appliedDiscount"`
	FinalPrice      int64      `json:"finalPrice"`
	Quantity        int64      `json:"quantity"`
	ItemType        string     `json:"itemType"`
	LinkedItemId    *string    `json:"linkedItemId,omitempty"`
	CreatedAt       *time.Time `json:"createdAt,omitempty"`
}

type OrderRelationResponse struct {
	RelationId    string     `json:"relationId"`
	SourceOrderId string     `json:"sourceOrderId"`
	TargetOrderId string     `json:"targetOrderId"`
	Type          string     `json:"type"`
	CreatedAt     *time.Time `json:"createdAt,omitempty"`
}

type PaymentResponse struct {
	PaymentId         string     `json:"paymentId"`
	OrderId           string     `json:"orderId"`
	PaymentMethod     string     `json:"paymentMethod"`
	Status            string     `json:"status"`
	Amount            int64      `json:"amount"`
	PaidAt            *time.Time `json:"paidAt,omitempty"`
	CreatedAt         *time.Time `json:"createdAt,omitempty"`
	UpdatedAt         *time.Time `json:"updatedAt,omitempty"`
	TransactionNo     *string    `json:"transactionNo,omitempty"`
	BankCode          *string    `json:"bankCode,omitempty"`
	CardType          *string    `json:"cardType,omitempty"`
	TxnRef            *string    `json:"txnRef,omitempty"`
	VnpayResponseCode *string    `json:"vnpayResponseCode,omitempty"`
	DeletedAt         *time.Time `json:"deletedAt,omitempty"`
}

type ShipmentResponse struct {
	ShipmentId     string     `json:"shipmentId"`
	OrderId        string     `json:"orderId"`
	Carrier        *string    `json:"carrier,omitempty"`
	TrackingNumber *string    `json:"trackingNumber,omitempty"`
	Status         string     `json:"status"`
	ShippedAt      *time.Time `json:"shippedAt,omitempty"`
	DeliveredAt    *time.Time `json:"deliveredAt,omitempty"`
	CreatedAt      *time.Time `json:"createdAt,omitempty"`
	UpdatedAt      *time.Time `json:"updatedAt,omitempty"`
	DeletedAt      *time.Time `json:"deletedAt,omitempty"`
}

type OrderDetailResponse struct {
	Order      *OrderResponse           `json:"order"`
	OrderItems []*OrderItemResponse     `json:"orderItems"`
	Relations  []*OrderRelationResponse `json:"relations"`
	Payment    *PaymentResponse         `json:"payment"`
	Shipment   *ShipmentResponse        `json:"shipment"`
}

type CreateOrderResponse struct {
	OrderDetail *OrderDetailResponse `json:"orderDetail"`
}
type CreateExchangeOrderResponse struct {
	OrderDetail *OrderDetailResponse `json:"orderDetail"`
}
type CreateReturnOrderResponse struct {
	OrderDetail *OrderDetailResponse `json:"orderDetail"`
}
type GetOrderResponse struct {
	OrderDetail *OrderDetailResponse `json:"orderDetail"`
}

type GetOrderRelationsByOrderIdResponse struct {
	PaginationResponse *dto.PaginationResponse  `json:"pagination"`
	Relations          []*OrderRelationResponse `json:"relations"`
}

type ListMyOrdersResponse struct {
	PaginationResponse *dto.PaginationResponse `json:"pagination"`
	Orders             []*OrderResponse        `json:"orders"`
}

type ListOrdersResponse struct {
	PaginationResponse *dto.PaginationResponse `json:"pagination"`
	Orders             []*OrderResponse        `json:"orders"`
}

type UpdateOrderStatusResponse struct {
	Order *OrderResponse `json:"order"`
}
type CancelOrderResponse struct {
	Order *OrderResponse `json:"order"`
}
type SoftDeleteOrderResponse struct {
	Order *OrderResponse `json:"order"`
}
type RestoreOrderResponse struct {
	Order *OrderResponse `json:"order"`
}
