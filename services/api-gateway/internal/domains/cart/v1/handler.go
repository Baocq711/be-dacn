package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	GetAllCarts(*gin.Context)
	GetCart(*gin.Context)
	GetCartById(*gin.Context)
	AddToCart(*gin.Context)
	AddToCartById(*gin.Context)
	UpdateCartItem(*gin.Context)
	RemoveFromCart(*gin.Context)
	ClearCart(*gin.Context)
	ClearCartById(*gin.Context)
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
	return &handler{service: deps.Service, mapper: deps.Mapper, validation: deps.Validation}
}

func (h *handler) GetAllCarts(c *gin.Context) {
	query, err := validate.Query[GetAllCartsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetAllCartsRequest{Query: *query}
	res, err := h.service.GetAllCarts(c.Request.Context(), h.mapper.ToGetAllCartsInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetAllCartsResponse(res))
}

func (h *handler) GetCart(c *gin.Context) {
	req := &GetCartRequest{}
	res, err := h.service.GetCart(c.Request.Context(), h.mapper.ToGetCartInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetCartResponse(res))
}

func (h *handler) GetCartById(c *gin.Context) {
	uri, err := validate.URI[GetCartUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetCartRequest{Uri: uri}
	res, err := h.service.GetCart(c.Request.Context(), h.mapper.ToGetCartInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetCartResponse(res))
}

func (h *handler) AddToCart(c *gin.Context) {
	body, err := validate.JSON[AddToCartBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &AddToCartRequest{Body: *body}
	res, err := h.service.AddToCart(c.Request.Context(), h.mapper.ToAddToCartInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Created(c, h.mapper.ToAddToCartResponse(res))
}

func (h *handler) AddToCartById(c *gin.Context) {
	uri, err := validate.URI[AddToCartUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[AddToCartBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &AddToCartRequest{Uri: uri, Body: *body}
	res, err := h.service.AddToCart(c.Request.Context(), h.mapper.ToAddToCartInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Created(c, h.mapper.ToAddToCartResponse(res))
}

func (h *handler) UpdateCartItem(c *gin.Context) {
	uri, err := validate.URI[UpdateCartItemUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[UpdateCartItemBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &UpdateCartItemRequest{Uri: *uri, Body: *body}
	res, err := h.service.UpdateCartItem(c.Request.Context(), h.mapper.ToUpdateCartItemInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToUpdateCartItemResponse(res))
}

func (h *handler) RemoveFromCart(c *gin.Context) {
	uri, err := validate.URI[RemoveFromCartUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &RemoveFromCartRequest{Uri: *uri}
	if err := h.service.RemoveFromCart(c.Request.Context(), h.mapper.ToRemoveFromCartInput(req)); err != nil {
		c.Error(err)
		return
	}
	response.NoContent(c)
}

func (h *handler) ClearCart(c *gin.Context) {
	req := &ClearCartRequest{}
	if err := h.service.ClearCart(c.Request.Context(), h.mapper.ToClearCartInput(req)); err != nil {
		c.Error(err)
		return
	}
	response.NoContent(c)
}

func (h *handler) ClearCartById(c *gin.Context) {
	uri, err := validate.URI[ClearCartUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &ClearCartRequest{Uri: uri}
	if err := h.service.ClearCart(c.Request.Context(), h.mapper.ToClearCartInput(req)); err != nil {
		c.Error(err)
		return
	}
	response.NoContent(c)
}
