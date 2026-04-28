package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	GetPointsBalance(*gin.Context)
	GetPointHistory(*gin.Context)
	EarnPoints(*gin.Context)
	RedeemPoints(*gin.Context)
	RefundPoints(*gin.Context)
}

type ManagementHandler interface {
	AdjustPoints(*gin.Context)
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

func (h *handler) GetPointsBalance(c *gin.Context) {
	uri, err := validate.URI[GetPointsBalanceUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &GetPointsBalanceRequest{
		Uri: *uri,
	}

	res, err := h.service.GetPointsBalance(c.Request.Context(), h.mapper.ToGetPointsBalanceInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetPointsBalanceResponse(res))
}

func (h *handler) GetPointHistory(c *gin.Context) {
	uri, err := validate.URI[GetPointHistoryUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	query, err := validate.Query[GetPointHistoryQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &GetPointHistoryRequest{
		Uri:   *uri,
		Query: *query,
	}

	res, err := h.service.GetPointHistory(c.Request.Context(), h.mapper.ToGetPointHistoryInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetPointHistoryResponse(res))
}

func (h *handler) EarnPoints(c *gin.Context) {
	body, err := validate.JSON[EarnPointsBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &EarnPointsRequest{
		Body: *body,
	}

	res, err := h.service.EarnPoints(c.Request.Context(), h.mapper.ToEarnPointsInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToEarnPointsResponse(res))
}

func (h *handler) RedeemPoints(c *gin.Context) {
	body, err := validate.JSON[RedeemPointsBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &RedeemPointsRequest{
		Body: *body,
	}

	res, err := h.service.RedeemPoints(c.Request.Context(), h.mapper.ToRedeemPointsInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToRedeemPointsResponse(res))
}

func (h *handler) RefundPoints(c *gin.Context) {
	body, err := validate.JSON[RefundPointsBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &RefundPointsRequest{
		Body: *body,
	}

	res, err := h.service.RefundPoints(c.Request.Context(), h.mapper.ToRefundPointsInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToRefundPointsResponse(res))
}

func (h *managementHandler) AdjustPoints(c *gin.Context) {
	body, err := validate.JSON[AdjustPointsBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &AdjustPointsRequest{
		Body: *body,
	}

	res, err := h.service.AdjustPoints(c.Request.Context(), h.mapper.ToAdjustPointsInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToAdjustPointsResponse(res))
}
