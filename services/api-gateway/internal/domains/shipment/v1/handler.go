package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	GetShipmentByOrderId(*gin.Context)
}

type ManagementHandler interface {
	GetShipment(*gin.Context)
	GetShipmentByOrderId(*gin.Context)
	GetShipmentByTrackingNumber(*gin.Context)
	ListShipments(*gin.Context)
	UpdateShipmentStatus(*gin.Context)
	UpdateTrackingInfo(*gin.Context)
	SoftDeleteShipment(*gin.Context)
	RestoreShipment(*gin.Context)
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

func (h *handler) GetShipmentByOrderId(c *gin.Context) {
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

	req := &GetShipmentByOrderIdRequest{
		Uri:   *uri,
		Query: *query,
	}

	res, err := h.service.GetShipmentByOrderId(c.Request.Context(), h.mapper.ToGetShipmentByOrderIdInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetShipmentByOrderIdResponse(res))
}

func (h *managementHandler) GetShipment(c *gin.Context) {
	uri, err := validate.URI[ShipmentIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	query, err := validate.Query[IncludeDeletedQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &GetShipmentRequest{
		Uri:   *uri,
		Query: *query,
	}

	res, err := h.service.GetShipment(c.Request.Context(), h.mapper.ToGetShipmentInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetShipmentResponse(res))
}

func (h *managementHandler) GetShipmentByOrderId(c *gin.Context) {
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

	req := &GetShipmentByOrderIdRequest{
		Uri:   *uri,
		Query: *query,
	}

	res, err := h.service.GetShipmentByOrderId(c.Request.Context(), h.mapper.ToGetShipmentByOrderIdInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetShipmentByOrderIdResponse(res))
}

func (h *managementHandler) GetShipmentByTrackingNumber(c *gin.Context) {
	uri, err := validate.URI[TrackingNumberUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	query, err := validate.Query[IncludeDeletedQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &GetShipmentByTrackingNumberRequest{
		Uri:   *uri,
		Query: *query,
	}

	res, err := h.service.GetShipmentByTrackingNumber(c.Request.Context(), h.mapper.ToGetShipmentByTrackingNumberInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetShipmentByTrackingNumberResponse(res))
}

func (h *managementHandler) ListShipments(c *gin.Context) {
	query, err := validate.Query[ListShipmentsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &ListShipmentsRequest{
		Query: *query,
	}

	res, err := h.service.ListShipments(c.Request.Context(), h.mapper.ToListShipmentsInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListShipmentsResponse(res))
}

func (h *managementHandler) UpdateShipmentStatus(c *gin.Context) {
	uri, err := validate.URI[ShipmentIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	body, err := validate.JSON[UpdateShipmentStatusBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &UpdateShipmentStatusRequest{
		Uri:  *uri,
		Body: *body,
	}

	res, err := h.service.UpdateShipmentStatus(c.Request.Context(), h.mapper.ToUpdateShipmentStatusInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToUpdateShipmentStatusResponse(res))
}

func (h *managementHandler) UpdateTrackingInfo(c *gin.Context) {
	uri, err := validate.URI[ShipmentIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	body, err := validate.JSON[UpdateTrackingInfoBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &UpdateTrackingInfoRequest{
		Uri:  *uri,
		Body: *body,
	}

	res, err := h.service.UpdateTrackingInfo(c.Request.Context(), h.mapper.ToUpdateTrackingInfoInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToUpdateTrackingInfoResponse(res))
}

func (h *managementHandler) SoftDeleteShipment(c *gin.Context) {
	uri, err := validate.URI[ShipmentIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &SoftDeleteShipmentRequest{
		Uri: *uri,
	}

	res, err := h.service.SoftDeleteShipment(c.Request.Context(), h.mapper.ToSoftDeleteShipmentInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToSoftDeleteShipmentResponse(res))
}

func (h *managementHandler) RestoreShipment(c *gin.Context) {
	uri, err := validate.URI[ShipmentIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &RestoreShipmentRequest{
		Uri: *uri,
	}

	res, err := h.service.RestoreShipment(c.Request.Context(), h.mapper.ToRestoreShipmentInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToRestoreShipmentResponse(res))
}
