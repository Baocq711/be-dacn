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

	body, err := validate.JSON[CreateReviewBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &CreateReviewRequest{
		Uri:  *uri,
		Body: *body,
	}

	res, err := h.service.CreateReview(c.Request.Context(), h.mapper.ToCreateReviewInput(req))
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

	req := &GetReviewByIdRequest{
		Uri: *uri,
	}

	res, err := h.service.GetReviewById(c.Request.Context(), h.mapper.ToGetReviewByIdInput(req))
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

	req := &ListReviewsByProductIdRequest{
		Uri:   *uri,
		Query: *query,
	}

	res, err := h.service.ListReviewsByProductId(c.Request.Context(), h.mapper.ToListReviewsByProductIdInput(req))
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

	req := &GetProductRatingStatsRequest{
		Uri: *uri,
	}

	res, err := h.service.GetProductRatingStats(c.Request.Context(), h.mapper.ToGetProductRatingStatsInput(req))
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

	req := &DeleteMyReviewRequest{
		Uri: *uri,
	}

	err = h.service.DeleteMyReview(c.Request.Context(), h.mapper.ToDeleteMyReviewInput(req))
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

	req := &ListReviewsRequest{
		Query: *query,
	}

	res, err := h.service.ListReviews(c.Request.Context(), h.mapper.ToListReviewsInput(req))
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

	body, err := validate.JSON[ModerateReviewBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &ModerateReviewRequest{
		Uri:  *uri,
		Body: *body,
	}

	res, err := h.service.ModerateReview(c.Request.Context(), h.mapper.ToModerateReviewInput(req))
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

	req := &DeleteReviewRequest{
		Uri: *uri,
	}

	err = h.service.DeleteReview(c.Request.Context(), h.mapper.ToDeleteReviewInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}
