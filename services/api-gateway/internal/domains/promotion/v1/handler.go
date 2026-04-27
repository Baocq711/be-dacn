package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	GetActivePromotions(*gin.Context)
	ValidatePromotion(*gin.Context)
	ListPromotions(*gin.Context)
	CreatePromotion(*gin.Context)
	GetPromotionById(*gin.Context)
	UpdatePromotion(*gin.Context)
	DeletePromotion(*gin.Context)
	GetPromotionUsageStats(*gin.Context)
}

type handler struct {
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

func (h *handler) GetActivePromotions(c *gin.Context) {
	query, err := validate.Query[GetActivePromotionsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.GetActivePromotions(c.Request.Context(), h.mapper.ToGetActivePromotionsInput(query))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetActivePromotionsResponse(res))
}

func (h *handler) ValidatePromotion(c *gin.Context) {
	req, err := validate.JSON[ValidatePromotionRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.ValidatePromotion(c.Request.Context(), h.mapper.ToValidatePromotionInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToValidatePromotionResponse(res))
}

func (h *handler) ListPromotions(c *gin.Context) {
	query, err := validate.Query[ListPromotionsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.ListPromotions(c.Request.Context(), h.mapper.ToListPromotionsInput(query))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListPromotionsResponse(res))
}

func (h *handler) CreatePromotion(c *gin.Context) {
	req, err := validate.JSON[CreatePromotionRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.CreatePromotion(c.Request.Context(), h.mapper.ToCreatePromotionInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, h.mapper.ToCreatePromotionResponse(res))
}

func (h *handler) GetPromotionById(c *gin.Context) {
	uri, err := validate.URI[GetPromotionByIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.GetPromotionById(c.Request.Context(), h.mapper.ToGetPromotionByIdInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetPromotionByIdResponse(res))
}

func (h *handler) UpdatePromotion(c *gin.Context) {
	uri, err := validate.URI[UpdatePromotionUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req, err := validate.JSON[UpdatePromotionRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	mapperReq := &UpdatePromotionMapperRequest{
		PromotionId: uri.PromotionId,
		Request:     *req,
	}

	res, err := h.service.UpdatePromotion(c.Request.Context(), h.mapper.ToUpdatePromotionInput(mapperReq))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToUpdatePromotionResponse(res))
}

func (h *handler) DeletePromotion(c *gin.Context) {
	uri, err := validate.URI[DeletePromotionUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	err = h.service.DeletePromotion(c.Request.Context(), h.mapper.ToDeletePromotionInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *handler) GetPromotionUsageStats(c *gin.Context) {
	uri, err := validate.URI[GetPromotionUsageStatsUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.GetPromotionUsageStats(c.Request.Context(), h.mapper.ToGetPromotionUsageStatsInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetPromotionUsageStatsResponse(res))
}
