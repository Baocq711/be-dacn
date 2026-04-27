package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	ListTags(*gin.Context)
	CreateTag(*gin.Context)
	GetTagById(*gin.Context)
	GetTagBySlug(*gin.Context)
	UpdateTag(*gin.Context)
	DeleteTag(*gin.Context)
	ListTagsByProductId(*gin.Context)
	AddProductTag(*gin.Context)
	RemoveProductTag(*gin.Context)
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

func (h *handler) ListTags(c *gin.Context) {
	query, err := validate.Query[ListTagsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.ListTags(c.Request.Context(), h.mapper.ToListTagsInput(query))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListTagsResponse(res))
}

func (h *handler) CreateTag(c *gin.Context) {
	req, err := validate.JSON[CreateTagRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.CreateTag(c.Request.Context(), h.mapper.ToCreateTagInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, h.mapper.ToCreateTagResponse(res))
}

func (h *handler) GetTagById(c *gin.Context) {
	uri, err := validate.URI[GetTagByIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.GetTagById(c.Request.Context(), h.mapper.ToGetTagByIdInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetTagByIdResponse(res))
}

func (h *handler) GetTagBySlug(c *gin.Context) {
	uri, err := validate.URI[GetTagBySlugUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.GetTagBySlug(c.Request.Context(), h.mapper.ToGetTagBySlugInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetTagBySlugResponse(res))
}

func (h *handler) UpdateTag(c *gin.Context) {
	uri, err := validate.URI[UpdateTagUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req, err := validate.JSON[UpdateTagRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	mapperReq := &UpdateTagMapperRequest{
		TagId:   uri.TagId,
		Request: *req,
	}

	res, err := h.service.UpdateTag(c.Request.Context(), h.mapper.ToUpdateTagInput(mapperReq))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToUpdateTagResponse(res))
}

func (h *handler) DeleteTag(c *gin.Context) {
	uri, err := validate.URI[DeleteTagUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	err = h.service.DeleteTag(c.Request.Context(), h.mapper.ToDeleteTagInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *handler) ListTagsByProductId(c *gin.Context) {
	uri, err := validate.URI[ListTagsByProductIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.ListTagsByProductId(c.Request.Context(), h.mapper.ToListTagsByProductIdInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListTagsByProductIdResponse(res))
}

func (h *handler) AddProductTag(c *gin.Context) {
	uri, err := validate.URI[AddProductTagUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	err = h.service.AddProductTag(c.Request.Context(), h.mapper.ToAddProductTagInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *handler) RemoveProductTag(c *gin.Context) {
	uri, err := validate.URI[RemoveProductTagUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	err = h.service.RemoveProductTag(c.Request.Context(), h.mapper.ToRemoveProductTagInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}
