package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	GetBulkDiscountTiersForProduct(*gin.Context)
	ListBulkDiscountTiers(*gin.Context)
	CreateBulkDiscountTier(*gin.Context)
	GetBulkDiscountTierById(*gin.Context)
	UpdateBulkDiscountTier(*gin.Context)
	DeleteBulkDiscountTier(*gin.Context)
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

func (h *handler) GetBulkDiscountTiersForProduct(c *gin.Context) {
	uri, err := validate.URI[GetBulkDiscountTiersForProductUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &GetBulkDiscountTiersForProductRequest{
		Uri: *uri,
	}

	res, err := h.service.GetBulkDiscountTiersForProduct(c.Request.Context(), h.mapper.ToGetBulkDiscountTiersForProductInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetBulkDiscountTiersForProductResponse(res))
}

func (h *handler) ListBulkDiscountTiers(c *gin.Context) {
	query, err := validate.Query[ListBulkDiscountTiersQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &ListBulkDiscountTiersRequest{
		Query: *query,
	}

	res, err := h.service.ListBulkDiscountTiers(c.Request.Context(), h.mapper.ToListBulkDiscountTiersInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListBulkDiscountTiersResponse(res))
}

func (h *handler) CreateBulkDiscountTier(c *gin.Context) {
	body, err := validate.JSON[CreateBulkDiscountTierBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &CreateBulkDiscountTierRequest{
		Body: *body,
	}

	res, err := h.service.CreateBulkDiscountTier(c.Request.Context(), h.mapper.ToCreateBulkDiscountTierInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, h.mapper.ToCreateBulkDiscountTierResponse(res))
}

func (h *handler) GetBulkDiscountTierById(c *gin.Context) {
	uri, err := validate.URI[GetBulkDiscountTierByIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &GetBulkDiscountTierByIdRequest{
		Uri: *uri,
	}

	res, err := h.service.GetBulkDiscountTierById(c.Request.Context(), h.mapper.ToGetBulkDiscountTierByIdInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetBulkDiscountTierByIdResponse(res))
}

func (h *handler) UpdateBulkDiscountTier(c *gin.Context) {
	uri, err := validate.URI[UpdateBulkDiscountTierUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	body, err := validate.JSON[UpdateBulkDiscountTierBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &UpdateBulkDiscountTierRequest{
		Uri:  *uri,
		Body: *body,
	}

	res, err := h.service.UpdateBulkDiscountTier(c.Request.Context(), h.mapper.ToUpdateBulkDiscountTierInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToUpdateBulkDiscountTierResponse(res))
}

func (h *handler) DeleteBulkDiscountTier(c *gin.Context) {
	uri, err := validate.URI[DeleteBulkDiscountTierUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &DeleteBulkDiscountTierRequest{
		Uri: *uri,
	}

	err = h.service.DeleteBulkDiscountTier(c.Request.Context(), h.mapper.ToDeleteBulkDiscountTierInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}
