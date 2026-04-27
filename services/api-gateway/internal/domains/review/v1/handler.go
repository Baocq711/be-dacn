package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	CreateReview(*gin.Context)
	GetReviewById(*gin.Context)
	ListReviewsByProductId(*gin.Context)
	GetProductRatingStats(*gin.Context)
	DeleteMyReview(*gin.Context)
	ListReviews(*gin.Context)
	ModerateReview(*gin.Context)
	DeleteReview(*gin.Context)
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

func (h *handler) CreateReview(c *gin.Context) {
	uri, err := validate.URI[CreateReviewUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req, err := validate.JSON[CreateReviewRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	mapperReq := &CreateReviewMapperRequest{
		ProductId: uri.ProductId,
		Request:   *req,
	}

	res, err := h.service.CreateReview(c.Request.Context(), h.mapper.ToCreateReviewInput(mapperReq))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, h.mapper.ToCreateReviewResponse(res))
}

func (h *handler) GetReviewById(c *gin.Context) {
	uri, err := validate.URI[GetReviewByIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.GetReviewById(c.Request.Context(), h.mapper.ToGetReviewByIdInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetReviewByIdResponse(res))
}

func (h *handler) ListReviewsByProductId(c *gin.Context) {
	uri, err := validate.URI[ListReviewsByProductIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	query, err := validate.Query[ListReviewsByProductIdQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	mapperReq := &ListReviewsByProductIdMapperRequest{
		ProductId: uri.ProductId,
		Query:     *query,
	}

	res, err := h.service.ListReviewsByProductId(c.Request.Context(), h.mapper.ToListReviewsByProductIdInput(mapperReq))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListReviewsByProductIdResponse(res))
}

func (h *handler) GetProductRatingStats(c *gin.Context) {
	uri, err := validate.URI[GetProductRatingStatsUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.GetProductRatingStats(c.Request.Context(), h.mapper.ToGetProductRatingStatsInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetProductRatingStatsResponse(res))
}

func (h *handler) DeleteMyReview(c *gin.Context) {
	uri, err := validate.URI[DeleteMyReviewUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	err = h.service.DeleteMyReview(c.Request.Context(), h.mapper.ToDeleteMyReviewInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *handler) ListReviews(c *gin.Context) {
	query, err := validate.Query[ListReviewsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.ListReviews(c.Request.Context(), h.mapper.ToListReviewsInput(query))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListReviewsResponse(res))
}

func (h *handler) ModerateReview(c *gin.Context) {
	uri, err := validate.URI[ModerateReviewUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req, err := validate.JSON[ModerateReviewRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	mapperReq := &ModerateReviewMapperRequest{
		ReviewId: uri.ReviewId,
		Request:  *req,
	}

	res, err := h.service.ModerateReview(c.Request.Context(), h.mapper.ToModerateReviewInput(mapperReq))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToModerateReviewResponse(res))
}

func (h *handler) DeleteReview(c *gin.Context) {
	uri, err := validate.URI[DeleteReviewUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	err = h.service.DeleteReview(c.Request.Context(), h.mapper.ToDeleteReviewInput(uri))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}
