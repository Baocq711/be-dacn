package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/dto"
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
	orderv1.UnimplementedShipmentServiceServer

	service    Service
	validation *validation.Validation
	mapper     dto.HandlerMapper
}

type managementHandler struct {
	orderv1.UnimplementedShipmentManagementServiceServer

	service    Service
	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) orderv1.ShipmentServiceServer {
	return &handler{
		service:    deps.Service,
		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func NewManagementHandler(deps HandlerDeps) orderv1.ShipmentManagementServiceServer {
	return &managementHandler{
		service:    deps.Service,
		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) GetShipmentByOrderId(ctx context.Context, msg *orderv1.GetShipmentByOrderIdRequest) (*orderv1.GetShipmentByOrderIdResponse, error) {
	req := h.mapper.ToGetShipmentByOrderIdRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetShipmentByOrderId(ctx, h.mapper.ToGetShipmentByOrderIdInput(req), md)
	return h.mapper.ToGetShipmentByOrderIdResponse(res), err
}

func (h *handler) GetShipmentByTrackingNumber(ctx context.Context, msg *orderv1.GetShipmentByTrackingNumberRequest) (*orderv1.GetShipmentByTrackingNumberResponse, error) {
	req := h.mapper.ToGetShipmentByTrackingNumberRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetShipmentByTrackingNumber(ctx, h.mapper.ToGetShipmentByTrackingNumberInput(req), md)
	return h.mapper.ToGetShipmentByTrackingNumberResponse(res), err
}

func (h *managementHandler) GetShipment(ctx context.Context, msg *orderv1.GetShipmentRequest) (*orderv1.GetShipmentResponse, error) {
	req := h.mapper.ToGetShipmentRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetShipment(ctx, h.mapper.ToGetShipmentInput(req), md)
	return h.mapper.ToGetShipmentResponse(res), err
}

func (h *managementHandler) GetShipmentByOrderId(ctx context.Context, msg *orderv1.GetShipmentByOrderIdRequest) (*orderv1.GetShipmentByOrderIdResponse, error) {
	req := h.mapper.ToGetShipmentByOrderIdRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetShipmentByOrderId(ctx, h.mapper.ToGetShipmentByOrderIdInput(req), md)
	return h.mapper.ToGetShipmentByOrderIdResponse(res), err
}

func (h *managementHandler) GetShipmentByTrackingNumber(ctx context.Context, msg *orderv1.GetShipmentByTrackingNumberRequest) (*orderv1.GetShipmentByTrackingNumberResponse, error) {
	req := h.mapper.ToGetShipmentByTrackingNumberRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetShipmentByTrackingNumber(ctx, h.mapper.ToGetShipmentByTrackingNumberInput(req), md)
	return h.mapper.ToGetShipmentByTrackingNumberResponse(res), err
}

func (h *managementHandler) ListShipments(ctx context.Context, msg *orderv1.ListShipmentsRequest) (*orderv1.ListShipmentsResponse, error) {
	req := h.mapper.ToListShipmentsRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListShipments(ctx, h.mapper.ToListShipmentsInput(req), md)
	return h.mapper.ToListShipmentsResponse(res), err
}

func (h *managementHandler) UpdateShipmentStatus(ctx context.Context, msg *orderv1.UpdateShipmentStatusRequest) (*orderv1.UpdateShipmentStatusResponse, error) {
	req := h.mapper.ToUpdateShipmentStatusRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UpdateShipmentStatus(ctx, h.mapper.ToUpdateShipmentStatusInput(req), md)
	return h.mapper.ToUpdateShipmentStatusResponse(res), err
}

func (h *managementHandler) UpdateTrackingInfo(ctx context.Context, msg *orderv1.UpdateTrackingInfoRequest) (*orderv1.UpdateTrackingInfoResponse, error) {
	req := h.mapper.ToUpdateTrackingInfoRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UpdateTrackingInfo(ctx, h.mapper.ToUpdateTrackingInfoInput(req), md)
	return h.mapper.ToUpdateTrackingInfoResponse(res), err
}

func (h *managementHandler) SoftDeleteShipment(ctx context.Context, msg *orderv1.SoftDeleteShipmentRequest) (*orderv1.SoftDeleteShipmentResponse, error) {
	req := h.mapper.ToSoftDeleteShipmentRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.SoftDeleteShipment(ctx, h.mapper.ToSoftDeleteShipmentInput(req), md)
	return h.mapper.ToSoftDeleteShipmentResponse(res), err
}

func (h *managementHandler) RestoreShipment(ctx context.Context, msg *orderv1.RestoreShipmentRequest) (*orderv1.RestoreShipmentResponse, error) {
	req := h.mapper.ToRestoreShipmentRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.RestoreShipment(ctx, h.mapper.ToRestoreShipmentInput(req), md)
	return h.mapper.ToRestoreShipmentResponse(res), err
}
