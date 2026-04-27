package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	ListVariantsByProductId(*gin.Context)
	CreateVariant(*gin.Context)
	GetVariantById(*gin.Context)
	GetVariantBySku(*gin.Context)
	UpdateVariant(*gin.Context)
	DeleteVariant(*gin.Context)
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

func (h *handler) ListVariantsByProductId(c *gin.Context) {
	uri, err := validate.URI[ListVariantsByProductIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	query, err := validate.Query[ListVariantsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	mapperReq := &ListVariantsByProductIdMapperRequest{
		ProductId: uri.ProductId,
		Query:     *query,
	}

	res, err := h.service.ListVariantsByProductId(c.Request.Context(), h.mapper.ToListVariantsByProductIdInput(mapperReq))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListVariantsByProductIdResponse(res))
}

func (h *handler) CreateVariant(c *gin.Context) {
	req, err := validate.JSON[CreateVariantRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	if productId := c.Param("productId"); productId != "" {
		mapperReq := &CreateVariantMapperRequest{
			Request: *req,
		}

		res, err := h.service.CreateVariant(c.Request.Context(), h.mapper.ToCreateVariantInput(mapperReq))
		if err != nil {
			c.Error(err)
			return
		}

		response.Created(c, h.mapper.ToCreateVariantResponse(res))
		return
	}

	mapperReq := &CreateVariantFromBodyMapperRequest{
		Request: *req,
	}

	res, err := h.service.CreateVariant(c.Request.Context(), h.mapper.ToCreateVariantFromBodyInput(mapperReq))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, h.mapper.ToCreateVariantResponse(res))
}

func (h *handler) GetVariantById(c *gin.Context) {
	uri, err := validate.URI[GetVariantByIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.GetVariantById(c.Request.Context(), h.mapper.ToGetVariantByIdInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetVariantByIdResponse(res))
}

func (h *handler) GetVariantBySku(c *gin.Context) {
	uri, err := validate.URI[GetVariantBySkuUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.GetVariantBySku(c.Request.Context(), h.mapper.ToGetVariantBySkuInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetVariantBySkuResponse(res))
}

func (h *handler) UpdateVariant(c *gin.Context) {
	uri, err := validate.URI[UpdateVariantUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req, err := validate.JSON[UpdateVariantRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	mapperReq := &UpdateVariantMapperRequest{
		VariantId: uri.VariantId,
		Request:   *req,
	}

	res, err := h.service.UpdateVariant(c.Request.Context(), h.mapper.ToUpdateVariantInput(mapperReq))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToUpdateVariantResponse(res))
}

func (h *handler) DeleteVariant(c *gin.Context) {
	uri, err := validate.URI[DeleteVariantUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	err = h.service.DeleteVariant(c.Request.Context(), h.mapper.ToDeleteVariantInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}
