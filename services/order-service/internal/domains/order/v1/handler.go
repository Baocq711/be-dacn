package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/dto"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type HandlerDeps struct {
	Service    Service
	Validation *validation.Validation
	Mapper     dto.HandlerMapper
}

type handler struct {
	orderv1.UnimplementedOrderServiceServer

	service    Service
	validation *validation.Validation
	mapper     dto.HandlerMapper
}

type managementHandler struct {
	orderv1.UnimplementedOrderManagementServiceServer

	service    Service
	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) orderv1.OrderServiceServer {
	return &handler{
		service:    deps.Service,
		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func NewManagementHandler(deps HandlerDeps) orderv1.OrderManagementServiceServer {
	return &managementHandler{
		service:    deps.Service,
		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) CreateOrder(ctx context.Context, msg *orderv1.CreateOrderRequest) (*orderv1.CreateOrderResponse, error) {
	req := h.mapper.ToCreateOrderRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CreateOrder(ctx, h.mapper.ToCreateOrderInput(req), md)
	return h.mapper.ToCreateOrderResponse(res), err
}

func (h *handler) CreateExchangeOrder(ctx context.Context, msg *orderv1.CreateExchangeOrderRequest) (*orderv1.CreateExchangeOrderResponse, error) {
	req := h.mapper.ToCreateExchangeOrderRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CreateExchangeOrder(ctx, h.mapper.ToCreateExchangeOrderInput(req), md)
	return h.mapper.ToCreateExchangeOrderResponse(res), err
}

func (h *handler) CreateReturnOrder(ctx context.Context, msg *orderv1.CreateReturnOrderRequest) (*orderv1.CreateReturnOrderResponse, error) {
	req := h.mapper.ToCreateReturnOrderRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CreateReturnOrder(ctx, h.mapper.ToCreateReturnOrderInput(req), md)
	return h.mapper.ToCreateReturnOrderResponse(res), err
}

func (h *handler) GetOrder(ctx context.Context, msg *orderv1.GetOrderRequest) (*orderv1.GetOrderResponse, error) {
	req := h.mapper.ToGetOrderRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetOrder(ctx, h.mapper.ToGetOrderInput(req), md)
	return h.mapper.ToGetOrderResponse(res), err
}

func (h *handler) GetOrderRelationsByOrderId(ctx context.Context, msg *orderv1.GetOrderRelationsByOrderIdRequest) (*orderv1.GetOrderRelationsByOrderIdResponse, error) {
	req := h.mapper.ToGetOrderRelationsByOrderIdRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetOrderRelationsByOrderId(ctx, h.mapper.ToGetOrderRelationsByOrderIdInput(req), md)
	return h.mapper.ToGetOrderRelationsByOrderIdResponse(res), err
}

func (h *handler) ListMyOrders(ctx context.Context, msg *orderv1.ListMyOrdersRequest) (*orderv1.ListMyOrdersResponse, error) {
	req := h.mapper.ToListMyOrdersRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListMyOrders(ctx, h.mapper.ToListMyOrdersInput(req), md)
	return h.mapper.ToListMyOrdersResponse(res), err
}

func (h *handler) CancelOrder(ctx context.Context, msg *orderv1.CancelOrderRequest) (*orderv1.CancelOrderResponse, error) {
	req := h.mapper.ToCancelOrderRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CancelOrder(ctx, h.mapper.ToCancelOrderInput(req), md)
	return h.mapper.ToCancelOrderResponse(res), err
}

func (h *managementHandler) GetOrder(ctx context.Context, msg *orderv1.GetOrderRequest) (*orderv1.GetOrderResponse, error) {
	req := h.mapper.ToGetOrderRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetOrderForManagement(ctx, h.mapper.ToGetOrderInput(req), md)
	return h.mapper.ToGetOrderResponse(res), err
}

func (h *managementHandler) GetOrderRelationsByOrderId(ctx context.Context, msg *orderv1.GetOrderRelationsByOrderIdRequest) (*orderv1.GetOrderRelationsByOrderIdResponse, error) {
	req := h.mapper.ToGetOrderRelationsByOrderIdRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetOrderRelationsByOrderIdForManagement(ctx, h.mapper.ToGetOrderRelationsByOrderIdInput(req), md)
	return h.mapper.ToGetOrderRelationsByOrderIdResponse(res), err
}

func (h *managementHandler) ListOrders(ctx context.Context, msg *orderv1.ListOrdersRequest) (*orderv1.ListOrdersResponse, error) {
	req := h.mapper.ToListOrdersRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListOrders(ctx, h.mapper.ToListOrdersInput(req), md)
	return h.mapper.ToListOrdersResponse(res), err
}

func (h *managementHandler) UpdateOrderStatus(ctx context.Context, msg *orderv1.UpdateOrderStatusRequest) (*orderv1.UpdateOrderStatusResponse, error) {
	req := h.mapper.ToUpdateOrderStatusRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UpdateOrderStatus(ctx, h.mapper.ToUpdateOrderStatusInput(req), md)
	return h.mapper.ToUpdateOrderStatusResponse(res), err
}

func (h *managementHandler) SoftDeleteOrder(ctx context.Context, msg *orderv1.SoftDeleteOrderRequest) (*orderv1.SoftDeleteOrderResponse, error) {
	req := h.mapper.ToSoftDeleteOrderRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.SoftDeleteOrder(ctx, h.mapper.ToSoftDeleteOrderInput(req), md)
	return h.mapper.ToSoftDeleteOrderResponse(res), err
}

func (h *managementHandler) RestoreOrder(ctx context.Context, msg *orderv1.RestoreOrderRequest) (*orderv1.RestoreOrderResponse, error) {
	req := h.mapper.ToRestoreOrderRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.RestoreOrder(ctx, h.mapper.ToRestoreOrderInput(req), md)
	return h.mapper.ToRestoreOrderResponse(res), err
}
