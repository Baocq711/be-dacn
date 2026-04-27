package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/review/v1/dto"
	reviewv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/protobuf/types/known/emptypb"
)

type HandlerDeps struct {
	ReviewService Service

	Validation *validation.Validation
	Mapper     dto.HandlerMapper
}

type handler struct {
	reviewv1.UnimplementedReviewServiceServer

	reviewService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) reviewv1.ReviewServiceServer {
	return &handler{
		reviewService: deps.ReviewService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

type managementHandler struct {
	reviewv1.UnimplementedReviewManagementServiceServer

	reviewService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) reviewv1.ReviewManagementServiceServer {
	return &managementHandler{
		reviewService: deps.ReviewService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) CreateReview(ctx context.Context, msg *reviewv1.CreateReviewRequest) (*reviewv1.CreateReviewResponse, error) {
	req := h.mapper.ToCreateReviewRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	input := h.mapper.ToCreateReviewInput(req)

	md := metadata.GetRequestMetadataFromContext(ctx)
	input.UserId = md.UserId

	res, err := h.reviewService.CreateReview(ctx, input)
	return h.mapper.ToCreateReviewResponse(res), err
}

func (h *handler) GetReviewById(ctx context.Context, msg *reviewv1.ReviewServiceGetReviewByIdRequest) (*reviewv1.ReviewServiceGetReviewByIdResponse, error) {
	req := h.mapper.ToGetReviewByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.reviewService.GetReviewById(ctx, h.mapper.ToGetReviewByIdInput(req))
	return h.mapper.ToReviewServiceGetReviewByIdResponse(res), err
}

func (h *handler) ListReviewsByProductId(ctx context.Context, msg *reviewv1.ListReviewsByProductIdRequest) (*reviewv1.ListReviewsByProductIdResponse, error) {
	req := h.mapper.ToListReviewsByProductIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.reviewService.ListReviewsByProductId(ctx, h.mapper.ToListReviewsByProductIdInput(req))
	return h.mapper.ToListReviewsByProductIdResponse(res), err
}

func (h *handler) GetProductRatingStats(ctx context.Context, msg *reviewv1.GetProductRatingStatsRequest) (*reviewv1.GetProductRatingStatsResponse, error) {
	req := h.mapper.ToGetProductRatingStatsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.reviewService.GetProductRatingStats(ctx, h.mapper.ToGetProductRatingStatsInput(req))
	return h.mapper.ToGetProductRatingStatsResponse(res), err
}

func (h *handler) DeleteMyReview(ctx context.Context, msg *reviewv1.DeleteReviewRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeleteReviewRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	err = h.reviewService.DeleteReview(ctx, h.mapper.ToDeleteReviewInput(req))
	return &emptypb.Empty{}, err
}

func (h *managementHandler) GetReviewById(ctx context.Context, msg *reviewv1.ReviewManagementServiceGetReviewByIdRequest) (*reviewv1.ReviewManagementServiceGetReviewByIdResponse, error) {
	req := h.mapper.ToReviewManagementServiceGetReviewByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.reviewService.GetReviewById(ctx, h.mapper.ToGetReviewByIdInput(req))
	return h.mapper.ToReviewManagementServiceGetReviewByIdResponse(res), err
}

func (h *managementHandler) ListReviews(ctx context.Context, msg *reviewv1.ListReviewsRequest) (*reviewv1.ListReviewsResponse, error) {
	req := h.mapper.ToListReviewsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.reviewService.ListReviews(ctx, h.mapper.ToListReviewsInput(req))
	return h.mapper.ToListReviewsResponse(res), err
}

func (h *managementHandler) ModerateReview(ctx context.Context, msg *reviewv1.ModerateReviewRequest) (*reviewv1.ModerateReviewResponse, error) {
	req := h.mapper.ToModerateReviewRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.reviewService.ModerateReview(ctx, h.mapper.ToModerateReviewInput(req))
	return h.mapper.ToModerateReviewResponse(res), err
}

func (h *managementHandler) DeleteReview(ctx context.Context, msg *reviewv1.DeleteReviewRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeleteReviewRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	err = h.reviewService.DeleteReview(ctx, h.mapper.ToDeleteReviewInput(req))
	return &emptypb.Empty{}, err
}
