package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/dto"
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
	productv1.UnimplementedPromotionServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) productv1.PromotionServiceServer {
	return &handler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) GetActivePromotions(ctx context.Context, msg *productv1.GetActivePromotionsRequest) (*productv1.GetActivePromotionsResponse, error) {
	req := h.mapper.ToGetActivePromotionsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetActivePromotions(ctx, h.mapper.ToGetActivePromotionsInput(req), md)
	return h.mapper.ToGetActivePromotionsResponse(res), err
}

func (h *handler) ValidatePromotion(ctx context.Context, msg *productv1.ValidatePromotionRequest) (*productv1.ValidatePromotionResponse, error) {
	req := h.mapper.ToValidatePromotionRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ValidatePromotion(ctx, h.mapper.ToValidatePromotionInput(req), md)
	return h.mapper.ToValidatePromotionResponse(res), err
}

type internalHandler struct {
	productv1.UnimplementedPromotionInternalServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewInternalHandler(deps HandlerDeps) productv1.PromotionInternalServiceServer {
	return &internalHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *internalHandler) RecordPromotionUsage(ctx context.Context, msg *productv1.RecordPromotionUsageRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToRecordPromotionUsageRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.RecordPromotionUsage(ctx, h.mapper.ToRecordPromotionUsageInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

type managementHandler struct {
	productv1.UnimplementedPromotionManagementServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) productv1.PromotionManagementServiceServer {
	return &managementHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *managementHandler) CreatePromotion(ctx context.Context, msg *productv1.CreatePromotionRequest) (*productv1.CreatePromotionResponse, error) {
	req := h.mapper.ToCreatePromotionRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CreatePromotion(ctx, h.mapper.ToCreatePromotionInput(req), md)
	return h.mapper.ToCreatePromotionResponse(res), err
}

func (h *managementHandler) UpdatePromotion(ctx context.Context, msg *productv1.UpdatePromotionRequest) (*productv1.UpdatePromotionResponse, error) {
	req := h.mapper.ToUpdatePromotionRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UpdatePromotion(ctx, h.mapper.ToUpdatePromotionInput(req), md)
	return h.mapper.ToUpdatePromotionResponse(res), err
}

func (h *managementHandler) GetPromotionById(ctx context.Context, msg *productv1.GetPromotionByIdRequest) (*productv1.GetPromotionByIdResponse, error) {
	req := h.mapper.ToGetPromotionByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetPromotionById(ctx, h.mapper.ToGetPromotionByIdInput(req), md)
	return h.mapper.ToGetPromotionByIdResponse(res), err
}

func (h *managementHandler) ListPromotions(ctx context.Context, msg *productv1.ListPromotionsRequest) (*productv1.ListPromotionsResponse, error) {
	req := h.mapper.ToListPromotionsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListPromotions(ctx, h.mapper.ToListPromotionsInput(req), md)
	return h.mapper.ToListPromotionsResponse(res), err
}

func (h *managementHandler) DeletePromotion(ctx context.Context, msg *productv1.DeletePromotionRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeletePromotionRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.DeletePromotion(ctx, h.mapper.ToDeletePromotionInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *managementHandler) GetPromotionUsageStats(ctx context.Context, msg *productv1.GetPromotionUsageStatsRequest) (*productv1.GetPromotionUsageStatsResponse, error) {
	req := h.mapper.ToGetPromotionUsageStatsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetPromotionUsageStats(ctx, h.mapper.ToGetPromotionUsageStatsInput(req), md)
	return h.mapper.ToGetPromotionUsageStatsResponse(res), err
}
