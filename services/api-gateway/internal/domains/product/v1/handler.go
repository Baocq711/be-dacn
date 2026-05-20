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
	VirtualTryOn(c *gin.Context)
	SearchProducts(c *gin.Context)
	AutocompleteProducts(c *gin.Context)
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

	req := &ListProductsRequest{
		Query: *query,
	}

	res, err := h.service.ListProducts(c.Request.Context(), h.mapper.ToListProductsInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListProductsResponse(res))
}

func (h *handler) CreateProduct(c *gin.Context) {
	body, err := validate.JSON[CreateProductBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &CreateProductRequest{
		Body: *body,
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

	req := &GetProductByIdRequest{
		Uri: *uri,
	}

	res, err := h.service.GetProductById(c.Request.Context(), h.mapper.ToGetProductByIdInput(req))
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

	req := &GetProductBySlugRequest{
		Uri: *uri,
	}

	res, err := h.service.GetProductBySlug(c.Request.Context(), h.mapper.ToGetProductBySlugInput(req))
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

	body, err := validate.JSON[UpdateProductBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &UpdateProductRequest{
		Uri:  *uri,
		Body: *body,
	}

	res, err := h.service.UpdateProduct(c.Request.Context(), h.mapper.ToUpdateProductInput(req))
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

	req := &DeleteProductRequest{
		Uri: *uri,
	}

	err = h.service.DeleteProduct(c.Request.Context(), h.mapper.ToDeleteProductInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *handler) VirtualTryOn(c *gin.Context) {
	body, err := validate.JSON[VirtualTryOnBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &VirtualTryOnRequest{
		Body: *body,
	}

	res, err := h.service.VirtualTryOn(c.Request.Context(), h.mapper.ToVirtualTryOnInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToVirtualTryOnResponse(res))
}

func (h *handler) SearchProducts(c *gin.Context) {
	query, err := validate.Query[SearchProductsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &SearchProductsRequest{
		Query: *query,
	}

	res, err := h.service.SearchProducts(c.Request.Context(), h.mapper.ToSearchProductsInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToSearchProductsResponse(res))
}

func (h *handler) AutocompleteProducts(c *gin.Context) {
	query, err := validate.Query[AutocompleteProductsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &AutocompleteProductsRequest{
		Query: *query,
	}

	res, err := h.service.AutocompleteProducts(c.Request.Context(), h.mapper.ToAutocompleteProductsInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToAutocompleteProductsResponse(res))
}
