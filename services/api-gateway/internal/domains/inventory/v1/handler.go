package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	CheckStock(*gin.Context)
	GetStockInfo(*gin.Context)
}

type ManagementHandler interface {
	UpdateStock(*gin.Context)
	SetLowStockThreshold(*gin.Context)
	SetAllowPreOrder(*gin.Context)
	ListLowStockVariants(*gin.Context)
	GetStockMovements(*gin.Context)
	ReserveStock(*gin.Context)
	ReleaseStock(*gin.Context)
	DeductStock(*gin.Context)
	ReturnStock(*gin.Context)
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

func (h *handler) CheckStock(c *gin.Context) {
	body, err := validate.JSON[CheckStockBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &CheckStockRequest{
		Body: *body,
	}

	res, err := h.service.CheckStock(c.Request.Context(), h.mapper.ToCheckStockInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToCheckStockResponse(res))
}

func (h *handler) GetStockInfo(c *gin.Context) {
	uri, err := validate.URI[GetStockInfoUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &GetStockInfoRequest{
		Uri: *uri,
	}

	res, err := h.service.GetStockInfo(c.Request.Context(), h.mapper.ToGetStockInfoInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetStockInfoResponse(res))
}

func (h *managementHandler) UpdateStock(c *gin.Context) {
	uri, err := validate.URI[UpdateStockUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	body, err := validate.JSON[UpdateStockBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &UpdateStockRequest{
		Uri:  *uri,
		Body: *body,
	}

	res, err := h.service.UpdateStock(c.Request.Context(), h.mapper.ToUpdateStockInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToUpdateStockResponse(res))
}

func (h *managementHandler) SetLowStockThreshold(c *gin.Context) {
	uri, err := validate.URI[SetLowStockThresholdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	body, err := validate.JSON[SetLowStockThresholdBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &SetLowStockThresholdRequest{
		Uri:  *uri,
		Body: *body,
	}

	res, err := h.service.SetLowStockThreshold(c.Request.Context(), h.mapper.ToSetLowStockThresholdInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToSetLowStockThresholdResponse(res))
}

func (h *managementHandler) SetAllowPreOrder(c *gin.Context) {
	uri, err := validate.URI[SetAllowPreOrderUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	body, err := validate.JSON[SetAllowPreOrderBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &SetAllowPreOrderRequest{
		Uri:  *uri,
		Body: *body,
	}

	res, err := h.service.SetAllowPreOrder(c.Request.Context(), h.mapper.ToSetAllowPreOrderInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToSetAllowPreOrderResponse(res))
}

func (h *managementHandler) ListLowStockVariants(c *gin.Context) {
	query, err := validate.Query[ListLowStockVariantsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &ListLowStockVariantsRequest{
		Query: *query,
	}

	res, err := h.service.ListLowStockVariants(c.Request.Context(), h.mapper.ToListLowStockVariantsInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListLowStockVariantsResponse(res))
}

func (h *managementHandler) GetStockMovements(c *gin.Context) {
	uri, err := validate.URI[GetStockMovementsUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	query, err := validate.Query[GetStockMovementsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &GetStockMovementsRequest{
		Uri:   *uri,
		Query: *query,
	}

	res, err := h.service.GetStockMovements(c.Request.Context(), h.mapper.ToGetStockMovementsInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetStockMovementsResponse(res))
}

func (h *managementHandler) ReserveStock(c *gin.Context) {
	body, err := validate.JSON[ReserveStockBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &ReserveStockRequest{
		Body: *body,
	}

	err = h.service.ReserveStock(c.Request.Context(), h.mapper.ToReserveStockInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *managementHandler) ReleaseStock(c *gin.Context) {
	body, err := validate.JSON[ReleaseStockBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &ReleaseStockRequest{
		Body: *body,
	}

	err = h.service.ReleaseStock(c.Request.Context(), h.mapper.ToReleaseStockInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *managementHandler) DeductStock(c *gin.Context) {
	body, err := validate.JSON[DeductStockBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &DeductStockRequest{
		Body: *body,
	}

	err = h.service.DeductStock(c.Request.Context(), h.mapper.ToDeductStockInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *managementHandler) ReturnStock(c *gin.Context) {
	body, err := validate.JSON[ReturnStockBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &ReturnStockRequest{
		Body: *body,
	}

	err = h.service.ReturnStock(c.Request.Context(), h.mapper.ToReturnStockInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}
