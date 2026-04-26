package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/loyalty/v1/dto"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type HandlerDeps struct {
	LoyaltyService Service

	Validation *validation.Validation
	Mapper     dto.HandlerMapper
}

// Public handler
type handler struct {
	authv1.UnimplementedLoyaltyServiceServer

	loyaltyService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) authv1.LoyaltyServiceServer {
	return &handler{
		loyaltyService: deps.LoyaltyService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) GetPointsBalance(ctx context.Context, msg *authv1.GetPointsBalanceRequest) (*authv1.GetPointsBalanceResponse, error) {
	req := h.mapper.ToGetPointsBalanceRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.loyaltyService.GetPointsBalance(ctx, h.mapper.ToGetPointsBalanceInput(req))
	if err != nil {
		return nil, err
	}
	return h.mapper.ToGetPointsBalanceResponse(res), nil
}

func (h *handler) GetPointHistory(ctx context.Context, msg *authv1.GetPointHistoryRequest) (*authv1.GetPointHistoryResponse, error) {
	req := h.mapper.ToGetPointHistoryRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.loyaltyService.GetPointHistory(ctx, h.mapper.ToGetPointHistoryInput(req))
	if err != nil {
		return nil, err
	}
	return h.mapper.ToGetPointHistoryResponse(res), nil
}

func (h *handler) EarnPoints(ctx context.Context, msg *authv1.EarnPointsRequest) (*authv1.EarnPointsResponse, error) {
	req := h.mapper.ToEarnPointsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.loyaltyService.EarnPoints(ctx, h.mapper.ToEarnPointsInput(req))
	if err != nil {
		return nil, err
	}
	return h.mapper.ToEarnPointsResponse(res), nil
}

func (h *handler) RedeemPoints(ctx context.Context, msg *authv1.RedeemPointsRequest) (*authv1.RedeemPointsResponse, error) {
	req := h.mapper.ToRedeemPointsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.loyaltyService.RedeemPoints(ctx, h.mapper.ToRedeemPointsInput(req))
	if err != nil {
		return nil, err
	}
	return h.mapper.ToRedeemPointsResponse(res), nil
}

func (h *handler) RefundPoints(ctx context.Context, msg *authv1.RefundPointsRequest) (*authv1.RefundPointsResponse, error) {
	req := h.mapper.ToRefundPointsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.loyaltyService.RefundPoints(ctx, h.mapper.ToRefundPointsInput(req))
	if err != nil {
		return nil, err
	}
	return h.mapper.ToRefundPointsResponse(res), nil
}

// Management handler (admin)
type managementHandler struct {
	authv1.UnimplementedLoyaltyManagementServiceServer

	loyaltyService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) authv1.LoyaltyManagementServiceServer {
	return &managementHandler{
		loyaltyService: deps.LoyaltyService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *managementHandler) AdjustPoints(ctx context.Context, msg *authv1.AdjustPointsRequest) (*authv1.AdjustPointsResponse, error) {
	req := h.mapper.ToAdjustPointsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.loyaltyService.AdjustPoints(ctx, h.mapper.ToAdjustPointsInput(req))
	if err != nil {
		return nil, err
	}
	return h.mapper.ToAdjustPointsResponse(res), nil
}
