package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	ListProducts(c *gin.Context)
	CreateProduct(c *gin.Context)
	GetProductById(c *gin.Context)
	GetProductBySlug(c *gin.Context)
	UpdateProduct(c *gin.Context)
	DeleteProduct(c *gin.Context)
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

func (h *handler) ListProducts(c *gin.Context) {
	query, err := validate.Query[ListProductsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.ListProducts(c.Request.Context(), h.mapper.ToListProductsInput(query))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListProductsResponse(res))
}

func (h *handler) CreateProduct(c *gin.Context) {
	req, err := validate.JSON[CreateProductRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.CreateProduct(c.Request.Context(), h.mapper.ToCreateProductInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, h.mapper.ToCreateProductResponse(res))
}

func (h *handler) GetProductById(c *gin.Context) {
	uri, err := validate.URI[GetProductByIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.GetProductById(c.Request.Context(), h.mapper.ToGetProductByIdInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetProductByIdResponse(res))
}

func (h *handler) GetProductBySlug(c *gin.Context) {
	uri, err := validate.URI[GetProductBySlugUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.GetProductBySlug(c.Request.Context(), h.mapper.ToGetProductBySlugInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetProductBySlugResponse(res))
}

func (h *handler) UpdateProduct(c *gin.Context) {
	uri, err := validate.URI[UpdateProductUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req, err := validate.JSON[UpdateProductRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	mapperReq := &UpdateProductMapperRequest{
		ProductId: uri.ProductId,
		Request:   *req,
	}

	res, err := h.service.UpdateProduct(c.Request.Context(), h.mapper.ToUpdateProductInput(mapperReq))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToUpdateProductResponse(res))
}

func (h *handler) DeleteProduct(c *gin.Context) {
	uri, err := validate.URI[DeleteProductUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	err = h.service.DeleteProduct(c.Request.Context(), h.mapper.ToDeleteProductInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}
