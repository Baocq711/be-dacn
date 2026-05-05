package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1/dto"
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
	productv1.UnimplementedInventoryServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) productv1.InventoryServiceServer {
	return &handler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) CheckStock(ctx context.Context, msg *productv1.CheckStockRequest) (*productv1.CheckStockResponse, error) {
	req := h.mapper.ToCheckStockRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CheckStock(ctx, h.mapper.ToCheckStockInput(req), md)
	return h.mapper.ToCheckStockProtoResponse(res), err
}

func (h *handler) GetStockInfo(ctx context.Context, msg *productv1.GetStockInfoRequest) (*productv1.GetStockInfoResponse, error) {
	req := h.mapper.ToGetStockInfoRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetStockInfo(ctx, h.mapper.ToGetStockInfoInput(req), md)
	return h.mapper.ToGetStockInfoProtoResponse(res), err
}

type internalHandler struct {
	productv1.UnimplementedInventoryInternalServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewInternalHandler(deps HandlerDeps) productv1.InventoryInternalServiceServer {
	return &internalHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *internalHandler) ReserveStock(ctx context.Context, msg *productv1.ReserveStockRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToReserveStockRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.ReserveStock(ctx, h.mapper.ToReserveStockInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *internalHandler) ReleaseStock(ctx context.Context, msg *productv1.ReleaseStockRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToReleaseStockRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.ReleaseStock(ctx, h.mapper.ToReleaseStockInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *internalHandler) DeductStock(ctx context.Context, msg *productv1.DeductStockRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeductStockRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.DeductStock(ctx, h.mapper.ToDeductStockInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *internalHandler) ReturnStock(ctx context.Context, msg *productv1.ReturnStockRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToReturnStockRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.ReturnStock(ctx, h.mapper.ToReturnStockInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

type managementHandler struct {
	productv1.UnimplementedInventoryManagementServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) productv1.InventoryManagementServiceServer {
	return &managementHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *managementHandler) UpdateStock(ctx context.Context, msg *productv1.UpdateStockRequest) (*productv1.UpdateStockResponse, error) {
	req := h.mapper.ToUpdateStockRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UpdateStock(ctx, h.mapper.ToUpdateStockInput(req), md)
	return h.mapper.ToUpdateStockProtoResponse(res), err
}

func (h *managementHandler) SetLowStockThreshold(ctx context.Context, msg *productv1.SetLowStockThresholdRequest) (*productv1.SetLowStockThresholdResponse, error) {
	req := h.mapper.ToSetLowStockThresholdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.SetLowStockThreshold(ctx, h.mapper.ToSetLowStockThresholdInput(req), md)
	return h.mapper.ToSetLowStockThresholdProtoResponse(res), err
}

func (h *managementHandler) SetAllowPreOrder(ctx context.Context, msg *productv1.SetAllowPreOrderRequest) (*productv1.SetAllowPreOrderResponse, error) {
	req := h.mapper.ToSetAllowPreOrderRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.SetAllowPreOrder(ctx, h.mapper.ToSetAllowPreOrderInput(req), md)
	return h.mapper.ToSetAllowPreOrderProtoResponse(res), err
}

func (h *managementHandler) ListLowStockVariants(ctx context.Context, msg *productv1.ListLowStockVariantsRequest) (*productv1.ListLowStockVariantsResponse, error) {
	req := h.mapper.ToListLowStockVariantsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListLowStockVariants(ctx, h.mapper.ToListLowStockVariantsInput(req), md)
	return h.mapper.ToListLowStockVariantsProtoResponse(res), err
}

func (h *managementHandler) GetStockMovements(ctx context.Context, msg *productv1.GetStockMovementsRequest) (*productv1.GetStockMovementsResponse, error) {
	req := h.mapper.ToGetStockMovementsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetStockMovements(ctx, h.mapper.ToGetStockMovementsInput(req), md)
	return h.mapper.ToGetStockMovementsProtoResponse(res), err
}
