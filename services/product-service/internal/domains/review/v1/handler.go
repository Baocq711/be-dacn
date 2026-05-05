package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/review/v1/dto"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/protobuf/types/known/emptypb"
)

type HandlerDeps struct {
	Service Service

	Validation *validation.Validation
	Mapper     dto.HandlerMapper
}

type handler struct {
	productv1.UnimplementedReviewServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) productv1.ReviewServiceServer {
	return &handler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

type managementHandler struct {
	productv1.UnimplementedReviewManagementServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) productv1.ReviewManagementServiceServer {
	return &managementHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) CreateReview(ctx context.Context, msg *productv1.CreateReviewRequest) (*productv1.CreateReviewResponse, error) {
	req := h.mapper.ToCreateReviewRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	input := h.mapper.ToCreateReviewInput(req)

	md := metadata.GetRequestMetadataFromContext(ctx)

	res, err := h.service.CreateReview(ctx, input, md)
	return h.mapper.ToCreateReviewResponse(res), err
}

func (h *handler) GetReviewById(ctx context.Context, msg *productv1.ReviewServiceGetReviewByIdRequest) (*productv1.ReviewServiceGetReviewByIdResponse, error) {
	req := h.mapper.ToGetReviewByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetReviewById(ctx, h.mapper.ToGetReviewByIdInput(req), md)
	return h.mapper.ToReviewServiceGetReviewByIdResponse(res), err
}

func (h *handler) ListReviewsByProductId(ctx context.Context, msg *productv1.ListReviewsByProductIdRequest) (*productv1.ListReviewsByProductIdResponse, error) {
	req := h.mapper.ToListReviewsByProductIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListReviewsByProductId(ctx, h.mapper.ToListReviewsByProductIdInput(req), md)
	return h.mapper.ToListReviewsByProductIdResponse(res), err
}

func (h *handler) GetProductRatingStats(ctx context.Context, msg *productv1.GetProductRatingStatsRequest) (*productv1.GetProductRatingStatsResponse, error) {
	req := h.mapper.ToGetProductRatingStatsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetProductRatingStats(ctx, h.mapper.ToGetProductRatingStatsInput(req), md)
	return h.mapper.ToGetProductRatingStatsResponse(res), err
}

func (h *handler) DeleteMyReview(ctx context.Context, msg *productv1.DeleteReviewRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeleteReviewRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.DeleteReview(ctx, h.mapper.ToDeleteReviewInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *managementHandler) GetReviewById(ctx context.Context, msg *productv1.ReviewManagementServiceGetReviewByIdRequest) (*productv1.ReviewManagementServiceGetReviewByIdResponse, error) {
	req := h.mapper.ToReviewManagementServiceGetReviewByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetReviewById(ctx, h.mapper.ToGetReviewByIdInput(req), md)
	return h.mapper.ToReviewManagementServiceGetReviewByIdResponse(res), err
}

func (h *managementHandler) ListReviews(ctx context.Context, msg *productv1.ListReviewsRequest) (*productv1.ListReviewsResponse, error) {
	req := h.mapper.ToListReviewsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListReviews(ctx, h.mapper.ToListReviewsInput(req), md)
	return h.mapper.ToListReviewsResponse(res), err
}

func (h *managementHandler) ModerateReview(ctx context.Context, msg *productv1.ModerateReviewRequest) (*productv1.ModerateReviewResponse, error) {
	req := h.mapper.ToModerateReviewRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ModerateReview(ctx, h.mapper.ToModerateReviewInput(req), md)
	return h.mapper.ToModerateReviewResponse(res), err
}

func (h *managementHandler) DeleteReview(ctx context.Context, msg *productv1.DeleteReviewRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeleteReviewRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.DeleteReview(ctx, h.mapper.ToDeleteReviewInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
