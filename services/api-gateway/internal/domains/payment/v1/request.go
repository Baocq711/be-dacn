package v1

import "github.com/Baocq711/be-dacn/shared/pkg/http/dto"

type PaymentIdUri struct {
	PaymentId string `uri:"paymentId" validate:"required,uuidv7" mod:"trim"`
}
type OrderIdUri struct {
	OrderId string `uri:"orderId" validate:"required,uuidv7" mod:"trim"`
}
type IncludeDeletedQuery struct {
	IncludeDeleted *bool `form:"includeDeleted" validate:"omitempty"`
}

type GetPaymentRequest struct {
	Uri   PaymentIdUri
	Query IncludeDeletedQuery
}
type GetPaymentByOrderIdRequest struct {
	Uri   OrderIdUri
	Query IncludeDeletedQuery
}

type ListPaymentsQuery struct {
	*dto.PaginationRequest
	OrderBy        *string `form:"orderBy" validate:"omitempty,oneof=created_at updated_at amount status" mod:"trim"`
	Status         *string `form:"status" validate:"omitempty,oneof=pending paid failed refunded" mod:"trim,lower"`
	PaymentMethod  *string `form:"paymentMethod" validate:"omitempty,oneof=cod bank_transfer credit_card e_wallet vnpay" mod:"trim,lower"`
	OrderId        *string `form:"orderId" validate:"omitempty,uuidv7" mod:"trim"`
	IncludeDeleted *bool   `form:"includeDeleted" validate:"omitempty"`
}

type ListPaymentsRequest struct{ Query ListPaymentsQuery }

type UpdatePaymentMethodBody struct {
	PaymentMethod string `json:"paymentMethod" validate:"required,oneof=cod bank_transfer credit_card e_wallet vnpay" mod:"trim,lower"`
}
type UpdatePaymentMethodRequest struct {
	Uri  OrderIdUri
	Body UpdatePaymentMethodBody
}

type UpdatePaymentStatusBody struct {
	Status string `json:"status" validate:"required,oneof=pending paid failed refunded" mod:"trim,lower"`
}
type UpdatePaymentStatusRequest struct {
	Uri  PaymentIdUri
	Body UpdatePaymentStatusBody
}

type RetryPaymentBody struct {
	PaymentMethod *string `json:"paymentMethod,omitempty" validate:"omitempty,oneof=cod bank_transfer credit_card e_wallet vnpay" mod:"trim,lower"`
}
type RetryPaymentRequest struct {
	Uri  OrderIdUri
	Body RetryPaymentBody
}

type CreatePaymentURLBody struct {
	Locale    string `json:"locale" validate:"required,oneof=vn en" mod:"trim,lower"`
	IpAddress string `json:"-"`
}
type CreatePaymentURLRequest struct {
	Uri  OrderIdUri
	Body CreatePaymentURLBody
}

type SoftDeletePaymentRequest struct{ Uri PaymentIdUri }
type RestorePaymentRequest struct{ Uri PaymentIdUri }

type RefundPaymentBody struct {
	Reason    string `json:"reason" validate:"required,min=1,max=1000" mod:"trim"`
	Amount    *int64 `json:"amount,omitempty" validate:"omitempty,gt=0"`
	IpAddress string `json:"-"`
}
type RefundPaymentRequest struct {
	Uri  OrderIdUri
	Body RefundPaymentBody
}
