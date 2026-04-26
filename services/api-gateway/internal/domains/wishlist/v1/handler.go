package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	GetWishlist(c *gin.Context)
	AddToWishlist(c *gin.Context)
	RemoveFromWishlist(c *gin.Context)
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

	res, err := h.service.GetWishlist(c.Request.Context(), h.mapper.ToGetWishlistInput(query))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetWishlistResponse(res))
}

func (h *handler) AddToWishlist(c *gin.Context) {
	req, err := validate.JSON[AddToWishlistRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	err = h.service.AddToWishlist(c.Request.Context(), h.mapper.ToAddToWishlistInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, nil, "Thêm vào danh sách yêu thích thành công")
}

func (h *handler) RemoveFromWishlist(c *gin.Context) {
	req, err := validate.JSON[RemoveFromWishlistRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	err = h.service.RemoveFromWishlist(c.Request.Context(), h.mapper.ToRemoveFromWishlistInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}
