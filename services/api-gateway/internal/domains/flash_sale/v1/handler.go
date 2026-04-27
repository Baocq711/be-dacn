package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	GetActiveFlashSales(*gin.Context)
	ListFlashSales(*gin.Context)
	CreateFlashSale(*gin.Context)
	GetFlashSaleById(*gin.Context)
	UpdateFlashSale(*gin.Context)
	DeleteFlashSale(*gin.Context)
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

func (h *handler) GetActiveFlashSales(c *gin.Context) {
	res, err := h.service.GetActiveFlashSales(c.Request.Context(), &GetActiveFlashSalesInput{})
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetActiveFlashSalesResponse(res))
}

func (h *handler) ListFlashSales(c *gin.Context) {
	query, err := validate.Query[ListFlashSalesQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.ListFlashSales(c.Request.Context(), h.mapper.ToListFlashSalesInput(query))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListFlashSalesResponse(res))
}

func (h *handler) CreateFlashSale(c *gin.Context) {
	req, err := validate.JSON[CreateFlashSaleRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.CreateFlashSale(c.Request.Context(), h.mapper.ToCreateFlashSaleInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, h.mapper.ToCreateFlashSaleResponse(res))
}

func (h *handler) GetFlashSaleById(c *gin.Context) {
	uri, err := validate.URI[GetFlashSaleByIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.GetFlashSaleById(c.Request.Context(), h.mapper.ToGetFlashSaleByIdInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetFlashSaleByIdResponse(res))
}

func (h *handler) UpdateFlashSale(c *gin.Context) {
	uri, err := validate.URI[UpdateFlashSaleUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req, err := validate.JSON[UpdateFlashSaleRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	mapperReq := &UpdateFlashSaleMapperRequest{
		FlashSaleId: uri.FlashSaleId,
		Request:     *req,
	}

	res, err := h.service.UpdateFlashSale(c.Request.Context(), h.mapper.ToUpdateFlashSaleInput(mapperReq))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToUpdateFlashSaleResponse(res))
}

func (h *handler) DeleteFlashSale(c *gin.Context) {
	uri, err := validate.URI[DeleteFlashSaleUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	err = h.service.DeleteFlashSale(c.Request.Context(), h.mapper.ToDeleteFlashSaleInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}
