package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type ShipmentAddressBody struct {
	Name         string `json:"name" validate:"required,min=1,max=255" mod:"trim"`
	Phone        string `json:"phone" validate:"required,min=8,max=20" mod:"trim"`
	ProvinceCode string `json:"provinceCode" validate:"required,max=32" mod:"trim"`
	DistrictCode string `json:"districtCode" validate:"required,max=32" mod:"trim"`
	WardCode     string `json:"wardCode" validate:"required,max=32" mod:"trim"`
	Detail       string `json:"detail" validate:"required,min=1,max=500" mod:"trim"`
}

type CreateOrderItemBody struct {
	ProductId string `json:"productId" validate:"required,uuidv7" mod:"trim"`
	VariantId string `json:"variantId" validate:"required,uuidv7" mod:"trim"`
	Quantity  int64  `json:"quantity" validate:"required,gt=0"`
}

type CreateOrderBody struct {
	OrderItems      []*CreateOrderItemBody `json:"orderItems" validate:"required,min=1,dive"`
	ShipmentAddress *ShipmentAddressBody   `json:"shipmentAddress" validate:"required"`
	PaymentMethod   string                 `json:"paymentMethod" validate:"required,oneof=cod bank_transfer credit_card e_wallet vnpay" mod:"trim,lower"`
	VoucherCode     *string                `json:"voucherCode,omitempty" validate:"omitempty,max=100" mod:"trim"`
	UsedPoint       *int64                 `json:"usedPoint,omitempty" validate:"omitempty,gte=0"`
	Note            *string                `json:"note,omitempty" validate:"omitempty,max=1000" mod:"trim"`
	CartId          *string                `json:"cartId,omitempty" validate:"omitempty,uuidv7" mod:"trim"`
}

type CreateOrderRequest struct{ Body CreateOrderBody }

type ParentOrderUri struct {
	ParentOrderId string `uri:"parentOrderId" validate:"required,uuidv7" mod:"trim"`
}

type ExchangeOrderItemBody struct {
	SourceOrderItemId string `json:"sourceOrderItemId" validate:"required,uuidv7" mod:"trim"`
	TargetVariantId   string `json:"targetVariantId" validate:"required,uuidv7" mod:"trim"`
	Quantity          int64  `json:"quantity" validate:"required,gt=0"`
}

type CreateExchangeOrderBody struct {
	Reason             string                   `json:"reason" validate:"required,min=1,max=1000" mod:"trim"`
	ExchangeOrderItems []*ExchangeOrderItemBody `json:"exchangeOrderItems" validate:"required,min=1,dive"`
	ShipmentAddress    *ShipmentAddressBody     `json:"shipmentAddress" validate:"required"`
	Note               *string                  `json:"note,omitempty" validate:"omitempty,max=1000" mod:"trim"`
}

type CreateExchangeOrderRequest struct {
	Uri  ParentOrderUri
	Body CreateExchangeOrderBody
}

type ReturnOrderItemBody struct {
	SourceOrderItemId string `json:"sourceOrderItemId" validate:"required,uuidv7" mod:"trim"`
	Quantity          int64  `json:"quantity" validate:"required,gt=0"`
}

type CreateReturnOrderBody struct {
	Reason           string                 `json:"reason" validate:"required,min=1,max=1000" mod:"trim"`
	ReturnOrderItems []*ReturnOrderItemBody `json:"returnOrderItems" validate:"required,min=1,dive"`
	ShipmentAddress  *ShipmentAddressBody   `json:"shipmentAddress" validate:"required"`
	Note             *string                `json:"note,omitempty" validate:"omitempty,max=1000" mod:"trim"`
}

type CreateReturnOrderRequest struct {
	Uri  ParentOrderUri
	Body CreateReturnOrderBody
}

type OrderIdUri struct {
	OrderId string `uri:"orderId" validate:"required,uuidv7" mod:"trim"`
}

type IncludeDeletedQuery struct {
	IncludeDeleted *bool `form:"includeDeleted" validate:"omitempty"`
}

type GetOrderRequest struct {
	Uri   OrderIdUri
	Query IncludeDeletedQuery
}

type GetOrderRelationsByOrderIdQuery struct {
	*dto.PaginationRequest
	OrderBy *string `form:"orderBy" validate:"omitempty,oneof=created_at type" mod:"trim"`
}

type GetOrderRelationsByOrderIdRequest struct {
	Uri   OrderIdUri
	Query GetOrderRelationsByOrderIdQuery
}

type ListMyOrdersQuery struct {
	*dto.PaginationRequest
	OrderBy        *string `form:"orderBy" validate:"omitempty,oneof=created_at updated_at final_amount status" mod:"trim"`
	Status         *string `form:"status" validate:"omitempty,oneof=pending confirmed packing handed_to_carrier delivering completed cancelled returned refunded" mod:"trim,lower"`
	OrderType      *string `form:"orderType" validate:"omitempty,oneof=standard exchange return" mod:"trim,lower"`
	PaymentMethod  *string `form:"paymentMethod" validate:"omitempty,oneof=cod bank_transfer credit_card e_wallet vnpay" mod:"trim,lower"`
	PaymentStatus  *string `form:"paymentStatus" validate:"omitempty,oneof=pending paid failed refunded" mod:"trim,lower"`
	ShipmentStatus *string `form:"shipmentStatus" validate:"omitempty,oneof=pending shipped in_transit delivered returned" mod:"trim,lower"`
}

type ListMyOrdersRequest struct{ Query ListMyOrdersQuery }

type ListOrdersQuery struct {
	*dto.PaginationRequest
	OrderBy        *string `form:"orderBy" validate:"omitempty,oneof=created_at updated_at final_amount status" mod:"trim"`
	Status         *string `form:"status" validate:"omitempty,oneof=pending confirmed packing handed_to_carrier delivering completed cancelled returned refunded" mod:"trim,lower"`
	OrderType      *string `form:"orderType" validate:"omitempty,oneof=standard exchange return" mod:"trim,lower"`
	PaymentMethod  *string `form:"paymentMethod" validate:"omitempty,oneof=cod bank_transfer credit_card e_wallet vnpay" mod:"trim,lower"`
	PaymentStatus  *string `form:"paymentStatus" validate:"omitempty,oneof=pending paid failed refunded" mod:"trim,lower"`
	ShipmentStatus *string `form:"shipmentStatus" validate:"omitempty,oneof=pending shipped in_transit delivered returned" mod:"trim,lower"`
	UserId         *string `form:"userId" validate:"omitempty,uuidv7" mod:"trim"`
	IncludeDeleted *bool   `form:"includeDeleted" validate:"omitempty"`
}

type ListOrdersRequest struct{ Query ListOrdersQuery }

type UpdateOrderStatusBody struct {
	Status string  `json:"status" validate:"required,oneof=pending confirmed packing handed_to_carrier delivering completed cancelled returned refunded" mod:"trim,lower"`
	Reason *string `json:"reason,omitempty" validate:"omitempty,max=1000" mod:"trim"`
}

type UpdateOrderStatusRequest struct {
	Uri  OrderIdUri
	Body UpdateOrderStatusBody
}

type CancelOrderBody struct {
	Reason *string `json:"reason,omitempty" validate:"omitempty,max=1000" mod:"trim"`
}

type CancelOrderRequest struct {
	Uri  OrderIdUri
	Body CancelOrderBody
}

type SoftDeleteOrderRequest struct{ Uri OrderIdUri }
type RestoreOrderRequest struct{ Uri OrderIdUri }
