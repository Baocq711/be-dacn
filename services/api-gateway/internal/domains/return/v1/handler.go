package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	CreateReturnRequest(c *gin.Context)
	GetReturnRequestById(c *gin.Context)
	ListMyReturnRequests(c *gin.Context)
	CancelReturnRequest(c *gin.Context)
}

type ManagementHandler interface {
	ListReturnRequestsForAdmin(c *gin.Context)
	ApproveReturnRequest(c *gin.Context)
	RejectReturnRequest(c *gin.Context)
	ConfirmReturnReceived(c *gin.Context)
	ProcessRefund(c *gin.Context)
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

func (h *handler) CreateReturnRequest(c *gin.Context) {
	body, err := validate.JSON[CreateReturnRequestBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &CreateReturnRequestRequest{Body: *body}
	res, err := h.service.CreateReturnRequest(c.Request.Context(), h.mapper.ToCreateReturnRequestInput(req), "")
	if err != nil {
		c.Error(err)
		return
	}
	response.Created(c, h.mapper.ToReturnRequestWithItemsResponseFromCreate(res))
}

func (h *handler) GetReturnRequestById(c *gin.Context) {
	uri, err := validate.URI[GetReturnUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetReturnRequest{Uri: *uri}
	res, err := h.service.GetReturnRequestById(c.Request.Context(), h.mapper.ToGetReturnRequestByIdInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToReturnRequestWithItemsResponseFromGet(res))
}

func (h *handler) ListMyReturnRequests(c *gin.Context) {
	query, err := validate.Query[ListReturnsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &ListReturnsRequest{Query: *query}
	res, err := h.service.ListMyReturnRequests(c.Request.Context(), h.mapper.ToListReturnRequestsInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToListReturnsResponse(res))
}

func (h *handler) CancelReturnRequest(c *gin.Context) {
	uri, err := validate.URI[GetReturnUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &CancelReturnRequest{Uri: *uri}
	if err := h.service.CancelReturnRequest(c.Request.Context(), h.mapper.ToCancelReturnInput(req)); err != nil {
		c.Error(err)
		return
	}
	response.NoContent(c)
}

func (h *managementHandler) ListReturnRequestsForAdmin(c *gin.Context) {
	query, err := validate.Query[ListReturnsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &ListReturnsRequest{Query: *query}
	res, err := h.service.ListReturnRequestsForAdmin(c.Request.Context(), h.mapper.ToListReturnRequestsInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToListReturnsResponse(res))
}

func (h *managementHandler) ApproveReturnRequest(c *gin.Context) {
	h.handleAdminAction(c, h.service.ApproveReturnRequest)
}

func (h *managementHandler) RejectReturnRequest(c *gin.Context) {
	h.handleAdminAction(c, h.service.RejectReturnRequest)
}

func (h *managementHandler) ConfirmReturnReceived(c *gin.Context) {
	h.handleAdminAction(c, h.service.ConfirmReturnReceived)
}

func (h *managementHandler) ProcessRefund(c *gin.Context) {
	h.handleAdminAction(c, h.service.ProcessRefund)
}

func (h *managementHandler) handleAdminAction(c *gin.Context, action func(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error)) {
	uri, err := validate.URI[GetReturnUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[AdminActionBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &AdminActionRequest{Uri: *uri, Body: *body}
	res, err := action(c.Request.Context(), h.mapper.ToAdminActionInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToReturnRequestWithItemsResponseFromGet(res))
}
