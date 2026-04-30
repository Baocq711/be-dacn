package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	GetPaymentByOrderId(*gin.Context)
	RetryPayment(*gin.Context)
	CreatePaymentURL(*gin.Context)
}
type ManagementHandler interface {
	GetPayment(*gin.Context)
	GetPaymentByOrderId(*gin.Context)
	ListPayments(*gin.Context)
	UpdatePaymentMethod(*gin.Context)
	UpdatePaymentStatus(*gin.Context)
	RetryPayment(*gin.Context)
	SoftDeletePayment(*gin.Context)
	RestorePayment(*gin.Context)
	RefundPayment(*gin.Context)
}

type handler struct {
	service           Service
	mapper            HandlerMapper
	validation        *validation.Validation
	frontendReturnURL string
}
type managementHandler struct {
	service           Service
	mapper            HandlerMapper
	validation        *validation.Validation
	frontendReturnURL string
}
type HandlerDeps struct {
	Service           Service
	Mapper            HandlerMapper
	Validation        *validation.Validation
	FrontendReturnURL string
}

func NewHandler(deps HandlerDeps) Handler {
	return &handler{
		service:           deps.Service,
		mapper:            deps.Mapper,
		validation:        deps.Validation,
		frontendReturnURL: deps.FrontendReturnURL,
	}
}
func NewManagementHandler(deps HandlerDeps) ManagementHandler {
	return &managementHandler{
		service:           deps.Service,
		mapper:            deps.Mapper,
		validation:        deps.Validation,
		frontendReturnURL: deps.FrontendReturnURL,
	}
}

func (h *handler) GetPaymentByOrderId(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetPaymentByOrderIdRequest{Uri: *uri}
	res, err := h.service.GetPaymentByOrderId(c.Request.Context(), h.mapper.ToGetPaymentByOrderIdInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetPaymentByOrderIdResponse(res))
}
func (h *handler) RetryPayment(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[RetryPaymentBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &RetryPaymentRequest{Uri: *uri, Body: *body}
	res, err := h.service.RetryPayment(c.Request.Context(), h.mapper.ToRetryPaymentInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToRetryPaymentResponse(res))
}
func (h *handler) CreatePaymentURL(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[CreatePaymentURLBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body.IpAddress = c.ClientIP()
	req := &CreatePaymentURLRequest{Uri: *uri, Body: *body}
	res, err := h.service.CreatePaymentURL(c.Request.Context(), h.mapper.ToCreatePaymentURLInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToCreatePaymentURLResponse(res))
}

func (h *managementHandler) GetPayment(c *gin.Context) {
	uri, err := validate.URI[PaymentIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	query, err := validate.Query[IncludeDeletedQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetPaymentRequest{Uri: *uri, Query: *query}
	res, err := h.service.GetPayment(c.Request.Context(), h.mapper.ToGetPaymentInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetPaymentResponse(res))
}
func (h *managementHandler) GetPaymentByOrderId(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	query, err := validate.Query[IncludeDeletedQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetPaymentByOrderIdRequest{Uri: *uri, Query: *query}
	res, err := h.service.GetPaymentByOrderId(c.Request.Context(), h.mapper.ToGetPaymentByOrderIdInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetPaymentByOrderIdResponse(res))
}
func (h *managementHandler) ListPayments(c *gin.Context) {
	query, err := validate.Query[ListPaymentsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &ListPaymentsRequest{Query: *query}
	res, err := h.service.ListPayments(c.Request.Context(), h.mapper.ToListPaymentsInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToListPaymentsResponse(res))
}
func (h *managementHandler) UpdatePaymentMethod(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[UpdatePaymentMethodBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &UpdatePaymentMethodRequest{Uri: *uri, Body: *body}
	res, err := h.service.UpdatePaymentMethod(c.Request.Context(), h.mapper.ToUpdatePaymentMethodInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToUpdatePaymentMethodResponse(res))
}
func (h *managementHandler) UpdatePaymentStatus(c *gin.Context) {
	uri, err := validate.URI[PaymentIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[UpdatePaymentStatusBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &UpdatePaymentStatusRequest{Uri: *uri, Body: *body}
	res, err := h.service.UpdatePaymentStatus(c.Request.Context(), h.mapper.ToUpdatePaymentStatusInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToUpdatePaymentStatusResponse(res))
}
func (h *managementHandler) RetryPayment(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[RetryPaymentBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &RetryPaymentRequest{Uri: *uri, Body: *body}
	res, err := h.service.RetryPayment(c.Request.Context(), h.mapper.ToRetryPaymentInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToRetryPaymentResponse(res))
}
func (h *managementHandler) SoftDeletePayment(c *gin.Context) {
	uri, err := validate.URI[PaymentIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &SoftDeletePaymentRequest{Uri: *uri}
	res, err := h.service.SoftDeletePayment(c.Request.Context(), h.mapper.ToSoftDeletePaymentInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToSoftDeletePaymentResponse(res))
}
func (h *managementHandler) RestorePayment(c *gin.Context) {
	uri, err := validate.URI[PaymentIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &RestorePaymentRequest{Uri: *uri}
	res, err := h.service.RestorePayment(c.Request.Context(), h.mapper.ToRestorePaymentInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToRestorePaymentResponse(res))
}
func (h *managementHandler) RefundPayment(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[RefundPaymentBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body.IpAddress = c.ClientIP()
	req := &RefundPaymentRequest{Uri: *uri, Body: *body}
	res, err := h.service.RefundPayment(c.Request.Context(), h.mapper.ToRefundPaymentInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToRefundPaymentResponse(res))
}
