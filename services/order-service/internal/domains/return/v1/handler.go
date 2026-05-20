package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/order-service/internal/domains/return/v1/dto"
	orderv1 "github.com/Baocq711/be-dacn/shared/pb/order/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/protobuf/types/known/emptypb"
)

type HandlerDeps struct {
	Service    Service
	Validation *validation.Validation
	Mapper     dto.HandlerMapper
}

type handler struct {
	orderv1.UnimplementedReturnServiceServer

	service    Service
	validation *validation.Validation
	mapper     dto.HandlerMapper
}

type managementHandler struct {
	orderv1.UnimplementedReturnManagementServiceServer

	service    Service
	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) orderv1.ReturnServiceServer {
	return &handler{
		service:    deps.Service,
		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func NewManagementHandler(deps HandlerDeps) orderv1.ReturnManagementServiceServer {
	return &managementHandler{
		service:    deps.Service,
		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) CreateReturnRequest(ctx context.Context, msg *orderv1.CreateReturnRequestRequest) (*orderv1.CreateReturnRequestResponse, error) {
	req := h.mapper.ToCreateReturnRequestRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CreateReturnRequest(ctx, h.mapper.ToCreateReturnRequestInput(req), md)
	return h.mapper.ToCreateReturnRequestResponse(res), err
}

func (h *handler) GetReturnRequestById(ctx context.Context, msg *orderv1.GetReturnRequestByIdRequest) (*orderv1.GetReturnRequestByIdResponse, error) {
	req := h.mapper.ToGetReturnRequestByIdRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetReturnRequestById(ctx, h.mapper.ToGetReturnRequestByIdInput(req), md)
	return h.mapper.ToGetReturnRequestByIdResponse(res), err
}

func (h *handler) ListMyReturnRequests(ctx context.Context, msg *orderv1.ListMyReturnRequestsRequest) (*orderv1.ListMyReturnRequestsResponse, error) {
	req := h.mapper.ToListMyReturnRequestsRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListMyReturnRequests(ctx, h.mapper.ToListMyReturnRequestsInput(req), md)
	return h.mapper.ToListMyReturnRequestsResponse(res), err
}

func (h *handler) CancelReturnRequest(ctx context.Context, msg *orderv1.CancelReturnRequestRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToCancelReturnRequestRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	if err := h.service.CancelReturnRequest(ctx, h.mapper.ToCancelReturnRequestInput(req), md); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *managementHandler) ListReturnRequestsForAdmin(ctx context.Context, msg *orderv1.ListReturnRequestsForAdminRequest) (*orderv1.ListReturnRequestsForAdminResponse, error) {
	req := h.mapper.ToListReturnRequestsForAdminRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListReturnRequestsForAdmin(ctx, h.mapper.ToListReturnRequestsForAdminInput(req), md)
	return h.mapper.ToListReturnRequestsForAdminResponse(res), err
}

func (h *managementHandler) ApproveReturnRequest(ctx context.Context, msg *orderv1.ApproveReturnRequestRequest) (*orderv1.GetReturnRequestByIdResponse, error) {
	req := h.mapper.ToApproveReturnRequestRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ApproveReturnRequest(ctx, h.mapper.ToApproveReturnRequestInput(req), md)
	return h.mapper.ToGetReturnRequestByIdResponse(res), err
}

func (h *managementHandler) RejectReturnRequest(ctx context.Context, msg *orderv1.RejectReturnRequestRequest) (*orderv1.GetReturnRequestByIdResponse, error) {
	req := h.mapper.ToRejectReturnRequestRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.RejectReturnRequest(ctx, h.mapper.ToRejectReturnRequestInput(req), md)
	return h.mapper.ToGetReturnRequestByIdResponse(res), err
}

func (h *managementHandler) ConfirmReturnReceived(ctx context.Context, msg *orderv1.ConfirmReturnReceivedRequest) (*orderv1.GetReturnRequestByIdResponse, error) {
	req := h.mapper.ToConfirmReturnReceivedRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ConfirmReturnReceived(ctx, h.mapper.ToConfirmReturnReceivedInput(req), md)
	return h.mapper.ToGetReturnRequestByIdResponse(res), err
}

func (h *managementHandler) ProcessRefund(ctx context.Context, msg *orderv1.ProcessRefundRequest) (*orderv1.GetReturnRequestByIdResponse, error) {
	req := h.mapper.ToProcessRefundRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ProcessRefund(ctx, h.mapper.ToProcessRefundInput(req), md)
	return h.mapper.ToGetReturnRequestByIdResponse(res), err
}
