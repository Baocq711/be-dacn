package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/promotion/v1/dto"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/protobuf/types/known/emptypb"
)

type HandlerDeps struct {
	PromotionService Service
	Validation       *validation.Validation
	Mapper           dto.HandlerMapper
}

type handler struct {
	productv1.UnimplementedPromotionServiceServer

	promotionService Service
	validation       *validation.Validation
	mapper           dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) productv1.PromotionServiceServer {
	return &handler{
		promotionService: deps.PromotionService,
		validation:       deps.Validation,
		mapper:           deps.Mapper,
	}
}

func (h *handler) GetActivePromotions(ctx context.Context, msg *productv1.GetActivePromotionsRequest) (*productv1.GetActivePromotionsResponse, error) {
	req := h.mapper.ToGetActivePromotionsRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.promotionService.GetActivePromotions(ctx, h.mapper.ToGetActivePromotionsInput(req))
	return h.mapper.ToGetActivePromotionsResponse(res), err
}

func (h *handler) ValidatePromotion(ctx context.Context, msg *productv1.ValidatePromotionRequest) (*productv1.ValidatePromotionResponse, error) {
	req := h.mapper.ToValidatePromotionRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.promotionService.ValidatePromotion(ctx, h.mapper.ToValidatePromotionInput(req))
	return h.mapper.ToValidatePromotionResponse(res), err
}

type internalHandler struct {
	productv1.UnimplementedPromotionInternalServiceServer

	promotionService Service
	validation       *validation.Validation
	mapper           dto.HandlerMapper
}

func NewInternalHandler(deps HandlerDeps) productv1.PromotionInternalServiceServer {
	return &internalHandler{
		promotionService: deps.PromotionService,
		validation:       deps.Validation,
		mapper:           deps.Mapper,
	}
}

func (h *internalHandler) RecordPromotionUsage(ctx context.Context, msg *productv1.RecordPromotionUsageRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToRecordPromotionUsageRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	err := h.promotionService.RecordPromotionUsage(ctx, h.mapper.ToRecordPromotionUsageInput(req))
	return &emptypb.Empty{}, err
}

type managementHandler struct {
	productv1.UnimplementedPromotionManagementServiceServer

	promotionService Service
	validation       *validation.Validation
	mapper           dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) productv1.PromotionManagementServiceServer {
	return &managementHandler{
		promotionService: deps.PromotionService,
		validation:       deps.Validation,
		mapper:           deps.Mapper,
	}
}

func (h *managementHandler) CreatePromotion(ctx context.Context, msg *productv1.CreatePromotionRequest) (*productv1.CreatePromotionResponse, error) {
	req := h.mapper.ToCreatePromotionRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.promotionService.CreatePromotion(ctx, h.mapper.ToCreatePromotionInput(req))
	return h.mapper.ToCreatePromotionResponse(res), err
}

func (h *managementHandler) UpdatePromotion(ctx context.Context, msg *productv1.UpdatePromotionRequest) (*productv1.UpdatePromotionResponse, error) {
	req := h.mapper.ToUpdatePromotionRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.promotionService.UpdatePromotion(ctx, h.mapper.ToUpdatePromotionInput(req))
	return h.mapper.ToUpdatePromotionResponse(res), err
}

func (h *managementHandler) GetPromotionById(ctx context.Context, msg *productv1.GetPromotionByIdRequest) (*productv1.GetPromotionByIdResponse, error) {
	req := h.mapper.ToGetPromotionByIdRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.promotionService.GetPromotionById(ctx, h.mapper.ToGetPromotionByIdInput(req))
	return h.mapper.ToGetPromotionByIdResponse(res), err
}

func (h *managementHandler) ListPromotions(ctx context.Context, msg *productv1.ListPromotionsRequest) (*productv1.ListPromotionsResponse, error) {
	req := h.mapper.ToListPromotionsRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.promotionService.ListPromotions(ctx, h.mapper.ToListPromotionsInput(req))
	return h.mapper.ToListPromotionsResponse(res), err
}

func (h *managementHandler) DeletePromotion(ctx context.Context, msg *productv1.DeletePromotionRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeletePromotionRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	err := h.promotionService.DeletePromotion(ctx, h.mapper.ToDeletePromotionInput(req))
	return &emptypb.Empty{}, err
}

func (h *managementHandler) GetPromotionUsageStats(ctx context.Context, msg *productv1.GetPromotionUsageStatsRequest) (*productv1.GetPromotionUsageStatsResponse, error) {
	req := h.mapper.ToGetPromotionUsageStatsRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.promotionService.GetPromotionUsageStats(ctx, h.mapper.ToGetPromotionUsageStatsInput(req))
	return h.mapper.ToGetPromotionUsageStatsResponse(res), err
}
