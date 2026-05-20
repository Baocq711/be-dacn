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
	validation *validation.Validation
}

type managementHandler struct {
	service    Service
	validation *validation.Validation
}

type HandlerDeps struct {
	Service    Service
	Validation *validation.Validation
}

func NewHandler(deps HandlerDeps) Handler {
	return &handler{service: deps.Service, validation: deps.Validation}
}

func NewManagementHandler(deps HandlerDeps) ManagementHandler {
	return &managementHandler{service: deps.Service, validation: deps.Validation}
}

func (h *handler) CreateReturnRequest(c *gin.Context) {
	body, err := validate.JSON[CreateReturnRequestBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	input := &CreateReturnRequestInput{
		OrderId:      body.OrderId,
		ReasonCode:   body.ReasonCode,
		ReasonText:   body.ReasonText,
		Photos:       body.Photos,
		RefundMethod: body.RefundMethod,
	}
	input.Items = make([]*CreateReturnRequestItemInput, len(body.Items))
	for i, it := range body.Items {
		input.Items[i] = &CreateReturnRequestItemInput{
			OrderItemId:   it.OrderItemId,
			Quantity:      it.Quantity,
			ItemCondition: it.ItemCondition,
		}
	}
	res, err := h.service.CreateReturnRequest(c.Request.Context(), input, "")
	if err != nil {
		c.Error(err)
		return
	}
	response.Created(c, buildResponseWithItems(res.ReturnRequest, res.Items))
}

func (h *handler) GetReturnRequestById(c *gin.Context) {
	uri, err := validate.URI[GetReturnUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	res, err := h.service.GetReturnRequestById(c.Request.Context(), &GetReturnRequestByIdInput{ReturnRequestId: uri.ReturnRequestId})
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, buildResponseWithItems(res.ReturnRequest, res.Items))
}

func (h *handler) ListMyReturnRequests(c *gin.Context) {
	query, err := validate.Query[ListReturnsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	res, err := h.service.ListMyReturnRequests(c.Request.Context(), &ListReturnRequestsInput{
		PaginationRequest: query.PaginationRequest,
		Status:            query.Status,
	})
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, buildListResponse(res))
}

func (h *handler) CancelReturnRequest(c *gin.Context) {
	uri, err := validate.URI[GetReturnUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	if err := h.service.CancelReturnRequest(c.Request.Context(), &CancelReturnInput{ReturnRequestId: uri.ReturnRequestId}); err != nil {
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
	res, err := h.service.ListReturnRequestsForAdmin(c.Request.Context(), &ListReturnRequestsInput{
		PaginationRequest: query.PaginationRequest,
		Status:            query.Status,
	})
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, buildListResponse(res))
}

func (h *managementHandler) ApproveReturnRequest(c *gin.Context) {
	handleAdminAction(c, h.validation, h.service.ApproveReturnRequest)
}

func (h *managementHandler) RejectReturnRequest(c *gin.Context) {
	handleAdminAction(c, h.validation, h.service.RejectReturnRequest)
}

func (h *managementHandler) ConfirmReturnReceived(c *gin.Context) {
	handleAdminAction(c, h.validation, h.service.ConfirmReturnReceived)
}

func (h *managementHandler) ProcessRefund(c *gin.Context) {
	handleAdminAction(c, h.validation, h.service.ProcessRefund)
}

func handleAdminAction(c *gin.Context, v *validation.Validation, action func(ctx context.Context, input *AdminActionInput) (*GetReturnRequestByIdResult, error)) {
	uri, err := validate.URI[GetReturnUri](c, v)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[AdminActionBody](c, v)
	if err != nil {
		c.Error(err)
		return
	}
	res, err := action(c.Request.Context(), &AdminActionInput{
		ReturnRequestId: uri.ReturnRequestId,
		AdminNote:       body.AdminNote,
	})
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, buildResponseWithItems(res.ReturnRequest, res.Items))
}

func buildResponseWithItems(r *ReturnRequest, items []*ReturnRequestItem) *ReturnRequestWithItemsResponse {
	itemResponses := make([]*ReturnRequestItemResponse, len(items))
	for i, it := range items {
		itemResponses[i] = ReturnRequestItemToResponse(it)
	}
	return &ReturnRequestWithItemsResponse{
		ReturnRequest: ReturnRequestToResponse(r),
		Items:         itemResponses,
	}
}

func buildListResponse(res *ListReturnRequestsResult) *ListReturnsResponse {
	out := &ListReturnsResponse{
		PaginationResponse: res.PaginationResponse,
	}
	out.ReturnRequests = make([]*ReturnRequestResponse, len(res.ReturnRequests))
	for i, r := range res.ReturnRequests {
		out.ReturnRequests[i] = ReturnRequestToResponse(r)
	}
	return out
}
