package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	ListCategories(c *gin.Context)
	CreateCategory(c *gin.Context)
	GetCategoryById(c *gin.Context)
	GetCategoryBySlug(c *gin.Context)
	UpdateCategory(c *gin.Context)
	DeleteCategory(c *gin.Context)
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

	req := &ListCategoriesRequest{
		Query: *query,
	}

	res, err := h.service.ListCategories(c.Request.Context(), h.mapper.ToListCategoriesInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListCategoriesResponse(res))
}

func (h *handler) CreateCategory(c *gin.Context) {
	body, err := validate.JSON[CreateCategoryBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &CreateCategoryRequest{
		Body: *body,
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

	req := &GetCategoryByIdRequest{
		Uri: *uri,
	}

	res, err := h.service.GetCategoryById(c.Request.Context(), h.mapper.ToGetCategoryByIdInput(req))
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

	req := &GetCategoryBySlugRequest{
		Uri: *uri,
	}

	res, err := h.service.GetCategoryBySlug(c.Request.Context(), h.mapper.ToGetCategoryBySlugInput(req))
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

	body, err := validate.JSON[UpdateCategoryBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &UpdateCategoryRequest{
		Uri:  *uri,
		Body: *body,
	}

	res, err := h.service.UpdateCategory(c.Request.Context(), h.mapper.ToUpdateCategoryInput(req))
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

	req := &DeleteCategoryRequest{
		Uri: *uri,
	}

	err = h.service.DeleteCategory(c.Request.Context(), h.mapper.ToDeleteCategoryInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}
