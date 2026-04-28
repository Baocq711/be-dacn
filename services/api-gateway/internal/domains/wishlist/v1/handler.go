package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	GetWishlist(*gin.Context)
	AddToWishlist(*gin.Context)
	RemoveFromWishlist(*gin.Context)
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

func (h *handler) GetWishlist(c *gin.Context) {
	query, err := validate.Query[GetWishlistQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &GetWishlistRequest{
		Query: *query,
	}

	res, err := h.service.GetWishlist(c.Request.Context(), h.mapper.ToGetWishlistInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetWishlistResponse(res))
}

func (h *handler) AddToWishlist(c *gin.Context) {
	body, err := validate.JSON[AddToWishlistBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &AddToWishlistRequest{
		Body: *body,
	}

	err = h.service.AddToWishlist(c.Request.Context(), h.mapper.ToAddToWishlistInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *handler) RemoveFromWishlist(c *gin.Context) {
	body, err := validate.JSON[RemoveFromWishlistBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &RemoveFromWishlistRequest{
		Body: *body,
	}

	err = h.service.RemoveFromWishlist(c.Request.Context(), h.mapper.ToRemoveFromWishlistInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}
