package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto"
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
	orderv1.UnimplementedPaymentServiceServer

	service    Service
	validation *validation.Validation
	mapper     dto.HandlerMapper
}

type managementHandler struct {
	orderv1.UnimplementedPaymentManagementServiceServer

	service    Service
	validation *validation.Validation
	mapper     dto.HandlerMapper
}

type internalHandler struct {
	orderv1.UnimplementedPaymentInternalServiceServer

	service    Service
	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) orderv1.PaymentServiceServer {
	return &handler{
		service:    deps.Service,
		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func NewManagementHandler(deps HandlerDeps) orderv1.PaymentManagementServiceServer {
	return &managementHandler{
		service:    deps.Service,
		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func NewInternalHandler(deps HandlerDeps) orderv1.PaymentInternalServiceServer {
	return &internalHandler{
		service:    deps.Service,
		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) GetPaymentByOrderId(ctx context.Context, msg *orderv1.GetPaymentByOrderIdRequest) (*orderv1.GetPaymentByOrderIdResponse, error) {
	req := h.mapper.ToGetPaymentByOrderIdRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetPaymentByOrderId(ctx, h.mapper.ToGetPaymentByOrderIdInput(req), md)
	return h.mapper.ToGetPaymentByOrderIdResponse(res), err
}

func (h *handler) RetryPayment(ctx context.Context, msg *orderv1.RetryPaymentRequest) (*orderv1.RetryPaymentResponse, error) {
	req := h.mapper.ToRetryPaymentRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.RetryPayment(ctx, h.mapper.ToRetryPaymentInput(req), md)
	return h.mapper.ToRetryPaymentResponse(res), err
}

func (h *handler) CreatePaymentUrl(ctx context.Context, msg *orderv1.CreatePaymentUrlRequest) (*orderv1.CreatePaymentUrlResponse, error) {
	req := h.mapper.ToCreatePaymentUrlRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CreatePaymentUrl(ctx, h.mapper.ToCreatePaymentUrlInput(req), md)
	return h.mapper.ToCreatePaymentUrlResponse(res), err
}

func (h *managementHandler) GetPayment(ctx context.Context, msg *orderv1.GetPaymentRequest) (*orderv1.GetPaymentResponse, error) {
	req := h.mapper.ToGetPaymentRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetPayment(ctx, h.mapper.ToGetPaymentInput(req), md)
	return h.mapper.ToGetPaymentResponse(res), err
}

func (h *managementHandler) GetPaymentByOrderId(ctx context.Context, msg *orderv1.GetPaymentByOrderIdRequest) (*orderv1.GetPaymentByOrderIdResponse, error) {
	req := h.mapper.ToGetPaymentByOrderIdRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetPaymentByOrderId(ctx, h.mapper.ToGetPaymentByOrderIdInput(req), md)
	return h.mapper.ToGetPaymentByOrderIdResponse(res), err
}

func (h *managementHandler) ListPayments(ctx context.Context, msg *orderv1.ListPaymentsRequest) (*orderv1.ListPaymentsResponse, error) {
	req := h.mapper.ToListPaymentsRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListPayments(ctx, h.mapper.ToListPaymentsInput(req), md)
	return h.mapper.ToListPaymentsResponse(res), err
}

func (h *managementHandler) UpdatePaymentMethod(ctx context.Context, msg *orderv1.UpdatePaymentMethodRequest) (*orderv1.UpdatePaymentMethodResponse, error) {
	req := h.mapper.ToUpdatePaymentMethodRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UpdatePaymentMethod(ctx, h.mapper.ToUpdatePaymentMethodInput(req), md)
	return h.mapper.ToUpdatePaymentMethodResponse(res), err
}

func (h *managementHandler) UpdatePaymentStatus(ctx context.Context, msg *orderv1.UpdatePaymentStatusRequest) (*orderv1.UpdatePaymentStatusResponse, error) {
	req := h.mapper.ToUpdatePaymentStatusRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UpdatePaymentStatus(ctx, h.mapper.ToUpdatePaymentStatusInput(req), md)
	return h.mapper.ToUpdatePaymentStatusResponse(res), err
}

func (h *managementHandler) RetryPayment(ctx context.Context, msg *orderv1.RetryPaymentRequest) (*orderv1.RetryPaymentResponse, error) {
	req := h.mapper.ToRetryPaymentRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.RetryPayment(ctx, h.mapper.ToRetryPaymentInput(req), md)
	return h.mapper.ToRetryPaymentResponse(res), err
}

func (h *managementHandler) SoftDeletePayment(ctx context.Context, msg *orderv1.SoftDeletePaymentRequest) (*orderv1.SoftDeletePaymentResponse, error) {
	req := h.mapper.ToSoftDeletePaymentRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.SoftDeletePayment(ctx, h.mapper.ToSoftDeletePaymentInput(req), md)
	return h.mapper.ToSoftDeletePaymentResponse(res), err
}

func (h *managementHandler) RestorePayment(ctx context.Context, msg *orderv1.RestorePaymentRequest) (*orderv1.RestorePaymentResponse, error) {
	req := h.mapper.ToRestorePaymentRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.RestorePayment(ctx, h.mapper.ToRestorePaymentInput(req), md)
	return h.mapper.ToRestorePaymentResponse(res), err
}

func (h *managementHandler) RefundPayment(ctx context.Context, msg *orderv1.RefundPaymentRequest) (*orderv1.RefundPaymentResponse, error) {
	req := h.mapper.ToRefundPaymentRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.RefundPayment(ctx, h.mapper.ToRefundPaymentInput(req), md)
	return h.mapper.ToRefundPaymentResponse(res), err
}

func (h *internalHandler) HandleVnpayIpn(ctx context.Context, msg *orderv1.VnpayIpnRequest) (*orderv1.VnpayIpnResponse, error) {
	req := h.mapper.ToVnpayIpnRequest(msg)
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.HandleVnpayIpn(ctx, h.mapper.ToVnpayIpnInput(req), md)
	return h.mapper.ToVnpayIpnResponse(res), err
}

func (h *internalHandler) HandleVnpayReturn(ctx context.Context, msg *orderv1.VnpayReturnRequest) (*orderv1.VnpayReturnResponse, error) {
	req := h.mapper.ToVnpayReturnRequest(msg)
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.HandleVnpayReturn(ctx, h.mapper.ToVnpayReturnInput(req), md)
	return h.mapper.ToVnpayReturnResponse(res), err
}
