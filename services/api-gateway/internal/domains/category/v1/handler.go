package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	ListCategories(*gin.Context)
	CreateCategory(*gin.Context)
	GetCategoryById(*gin.Context)
	GetCategoryBySlug(*gin.Context)
	UpdateCategory(*gin.Context)
	DeleteCategory(*gin.Context)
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

func (h *handler) ListCategories(c *gin.Context) {
	query, err := validate.Query[ListCategoriesQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.ListCategories(c.Request.Context(), h.mapper.ToListCategoriesInput(query))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListCategoriesResponse(res))
}

func (h *handler) CreateCategory(c *gin.Context) {
	req, err := validate.JSON[CreateCategoryRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.CreateCategory(c.Request.Context(), h.mapper.ToCreateCategoryInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, h.mapper.ToCreateCategoryResponse(res))
}

func (h *handler) GetCategoryById(c *gin.Context) {
	uri, err := validate.URI[GetCategoryByIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.GetCategoryById(c.Request.Context(), h.mapper.ToGetCategoryByIdInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetCategoryByIdResponse(res))
}

func (h *handler) GetCategoryBySlug(c *gin.Context) {
	uri, err := validate.URI[GetCategoryBySlugUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.GetCategoryBySlug(c.Request.Context(), h.mapper.ToGetCategoryBySlugInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetCategoryBySlugResponse(res))
}

func (h *handler) UpdateCategory(c *gin.Context) {
	uri, err := validate.URI[UpdateCategoryUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req, err := validate.JSON[UpdateCategoryRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	mapperReq := &UpdateCategoryMapperRequest{
		CategoryId: uri.CategoryId,
		Request:    *req,
	}

	res, err := h.service.UpdateCategory(c.Request.Context(), h.mapper.ToUpdateCategoryInput(mapperReq))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToUpdateCategoryResponse(res))
}

func (h *handler) DeleteCategory(c *gin.Context) {
	uri, err := validate.URI[DeleteCategoryUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	err = h.service.DeleteCategory(c.Request.Context(), h.mapper.ToDeleteCategoryInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}
