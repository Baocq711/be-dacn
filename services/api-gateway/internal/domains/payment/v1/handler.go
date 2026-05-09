package v1

import (
	"fmt"
	"net/http"

	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	GetPaymentByOrderId(*gin.Context)
	RetryPayment(*gin.Context)
	CreatePaymentUrl(*gin.Context)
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

type InternalHandler interface {
	VnpayIpn(*gin.Context)
	VnpayReturn(*gin.Context)
}

type handler struct {
	service    Service
	mapper     HandlerMapper
	validation *validation.Validation
}

type managementHandler struct {
	service    Service
	mapper     HandlerMapper
	validation *validation.Validation
}

type internalHandler struct {
	service    Service
	mapper     HandlerMapper
	validation *validation.Validation

	frontendReturnUrl string
}

type HandlerDeps struct {
	Service    Service
	Mapper     HandlerMapper
	Validation *validation.Validation
}

type InternalHandlerDeps struct {
	Service           Service
	Mapper            HandlerMapper
	Validation        *validation.Validation
	FrontendReturnUrl string
}

func NewHandler(deps HandlerDeps) Handler {
	return &handler{
		service:    deps.Service,
		mapper:     deps.Mapper,
		validation: deps.Validation,
	}
}
func NewManagementHandler(deps HandlerDeps) ManagementHandler {
	return &managementHandler{
		service:    deps.Service,
		mapper:     deps.Mapper,
		validation: deps.Validation,
	}
}
func NewInternalHandler(deps InternalHandlerDeps) InternalHandler {
	return &internalHandler{
		service:           deps.Service,
		mapper:            deps.Mapper,
		validation:        deps.Validation,
		frontendReturnUrl: deps.FrontendReturnUrl,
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
func (h *handler) CreatePaymentUrl(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[CreatePaymentUrlBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body.IpAddress = c.ClientIP()
	req := &CreatePaymentUrlRequest{Uri: *uri, Body: *body}
	res, err := h.service.CreatePaymentUrl(c.Request.Context(), h.mapper.ToCreatePaymentUrlInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToCreatePaymentUrlResponse(res))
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
	res, err := h.service.GetPaymentByOrderIdForManagement(c.Request.Context(), h.mapper.ToGetPaymentByOrderIdInput(req))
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
	res, err := h.service.RetryPaymentForManagement(c.Request.Context(), h.mapper.ToRetryPaymentInput(req))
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

func (h *internalHandler) VnpayIpn(c *gin.Context) {
	query, err := validate.Query[VnpayIpnQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &VnpayIpnRequest{Query: *query}
	res, err := h.service.VnpayIpn(c.Request.Context(), h.mapper.ToVnpayIpnInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, &VnpayIpnResponse{RspCode: res.RspCode, Message: res.Message})
}

func (h *internalHandler) VnpayReturn(c *gin.Context) {
	query, err := validate.Query[VnpayReturnQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &VnpayReturnRequest{Query: *query}
	res, err := h.service.VnpayReturn(c.Request.Context(), h.mapper.ToVnpayReturnInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	redirectUrl := fmt.Sprintf("%s?status=%s&orderId=%s&amount=%d&message=%s",
		h.frontendReturnUrl, res.Status, res.OrderId, res.Amount, res.Message)
	c.Redirect(http.StatusFound, redirectUrl)
}
