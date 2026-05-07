package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	CreateOrder(*gin.Context)
	CreateExchangeOrder(*gin.Context)
	CreateReturnOrder(*gin.Context)
	GetOrder(*gin.Context)
	GetOrderRelationsByOrderId(*gin.Context)
	ListMyOrders(*gin.Context)
	CancelOrder(*gin.Context)
}

type ManagementHandler interface {
	GetOrder(*gin.Context)
	GetOrderRelationsByOrderId(*gin.Context)
	ListOrders(*gin.Context)
	UpdateOrderStatus(*gin.Context)
	SoftDeleteOrder(*gin.Context)
	RestoreOrder(*gin.Context)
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

type HandlerDeps struct {
	Service    Service
	Mapper     HandlerMapper
	Validation *validation.Validation
}

func NewHandler(deps HandlerDeps) Handler {
	return &handler{service: deps.Service, mapper: deps.Mapper, validation: deps.Validation}
}
func NewManagementHandler(deps HandlerDeps) ManagementHandler {
	return &managementHandler{service: deps.Service, mapper: deps.Mapper, validation: deps.Validation}
}

func (h *handler) CreateOrder(c *gin.Context) {
	body, err := validate.JSON[CreateOrderBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &CreateOrderRequest{Body: *body}
	res, err := h.service.CreateOrder(c.Request.Context(), h.mapper.ToCreateOrderInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Created(c, h.mapper.ToCreateOrderResponse(res))
}
func (h *handler) CreateExchangeOrder(c *gin.Context) {
	uri, err := validate.URI[ParentOrderUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[CreateExchangeOrderBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &CreateExchangeOrderRequest{Uri: *uri, Body: *body}
	res, err := h.service.CreateExchangeOrder(c.Request.Context(), h.mapper.ToCreateExchangeOrderInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Created(c, h.mapper.ToCreateExchangeOrderResponse(res))
}
func (h *handler) CreateReturnOrder(c *gin.Context) {
	uri, err := validate.URI[ParentOrderUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[CreateReturnOrderBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &CreateReturnOrderRequest{Uri: *uri, Body: *body}
	res, err := h.service.CreateReturnOrder(c.Request.Context(), h.mapper.ToCreateReturnOrderInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Created(c, h.mapper.ToCreateReturnOrderResponse(res))
}
func (h *handler) GetOrder(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetOrderRequest{Uri: *uri}
	res, err := h.service.GetOrder(c.Request.Context(), h.mapper.ToGetOrderInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetOrderResponse(res))
}
func (h *handler) GetOrderRelationsByOrderId(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	query, err := validate.Query[GetOrderRelationsByOrderIdQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetOrderRelationsByOrderIdRequest{Uri: *uri, Query: *query}
	res, err := h.service.GetOrderRelationsByOrderId(c.Request.Context(), h.mapper.ToGetOrderRelationsByOrderIdInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetOrderRelationsByOrderIdResponse(res))
}
func (h *handler) ListMyOrders(c *gin.Context) {
	query, err := validate.Query[ListMyOrdersQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &ListMyOrdersRequest{Query: *query}
	res, err := h.service.ListMyOrders(c.Request.Context(), h.mapper.ToListMyOrdersInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToListMyOrdersResponse(res))
}
func (h *handler) CancelOrder(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[CancelOrderBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &CancelOrderRequest{Uri: *uri, Body: *body}
	res, err := h.service.CancelOrder(c.Request.Context(), h.mapper.ToCancelOrderInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToCancelOrderResponse(res))
}

func (h *managementHandler) GetOrder(c *gin.Context) {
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
	req := &GetOrderRequest{Uri: *uri, Query: *query}
	res, err := h.service.GetOrderForManagement(c.Request.Context(), h.mapper.ToGetOrderInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetOrderResponse(res))
}
func (h *managementHandler) GetOrderRelationsByOrderId(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	query, err := validate.Query[GetOrderRelationsByOrderIdQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetOrderRelationsByOrderIdRequest{Uri: *uri, Query: *query}
	res, err := h.service.GetOrderRelationsByOrderIdForManagement(c.Request.Context(), h.mapper.ToGetOrderRelationsByOrderIdInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetOrderRelationsByOrderIdResponse(res))
}
func (h *managementHandler) ListOrders(c *gin.Context) {
	query, err := validate.Query[ListOrdersQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &ListOrdersRequest{Query: *query}
	res, err := h.service.ListOrders(c.Request.Context(), h.mapper.ToListOrdersInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToListOrdersResponse(res))
}
func (h *managementHandler) UpdateOrderStatus(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[UpdateOrderStatusBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &UpdateOrderStatusRequest{Uri: *uri, Body: *body}
	res, err := h.service.UpdateOrderStatus(c.Request.Context(), h.mapper.ToUpdateOrderStatusInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToUpdateOrderStatusResponse(res))
}
func (h *managementHandler) SoftDeleteOrder(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &SoftDeleteOrderRequest{Uri: *uri}
	res, err := h.service.SoftDeleteOrder(c.Request.Context(), h.mapper.ToSoftDeleteOrderInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToSoftDeleteOrderResponse(res))
}
func (h *managementHandler) RestoreOrder(c *gin.Context) {
	uri, err := validate.URI[OrderIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &RestoreOrderRequest{Uri: *uri}
	res, err := h.service.RestoreOrder(c.Request.Context(), h.mapper.ToRestoreOrderInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToRestoreOrderResponse(res))
}
