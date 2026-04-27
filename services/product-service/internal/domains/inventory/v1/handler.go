package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/inventory/v1/dto"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/protobuf/types/known/emptypb"
)

type HandlerDeps struct {
	InventoryService Service
	Validation       *validation.Validation
	Mapper           dto.HandlerMapper
}

// Public handler — InventoryServiceServer

type handler struct {
	productv1.UnimplementedInventoryServiceServer
	inventoryService Service
	validation       *validation.Validation
	mapper           dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) productv1.InventoryServiceServer {
	return &handler{
		inventoryService: deps.InventoryService,
		validation:       deps.Validation,
		mapper:           deps.Mapper,
	}
}

func (h *handler) CheckStock(ctx context.Context, msg *productv1.CheckStockRequest) (*productv1.CheckStockResponse, error) {
	req := h.mapper.ToCheckStockRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.inventoryService.CheckStock(ctx, h.mapper.ToCheckStockInput(req))
	return h.mapper.ToCheckStockProtoResponse(res), err
}

func (h *handler) GetStockInfo(ctx context.Context, msg *productv1.GetStockInfoRequest) (*productv1.GetStockInfoResponse, error) {
	req := h.mapper.ToGetStockInfoRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.inventoryService.GetStockInfo(ctx, h.mapper.ToGetStockInfoInput(req))
	return h.mapper.ToGetStockInfoProtoResponse(res), err
}

// Internal handler — InventoryInternalServiceServer

type internalHandler struct {
	productv1.UnimplementedInventoryInternalServiceServer
	inventoryService Service
	validation       *validation.Validation
	mapper           dto.HandlerMapper
}

func NewInternalHandler(deps HandlerDeps) productv1.InventoryInternalServiceServer {
	return &internalHandler{
		inventoryService: deps.InventoryService,
		validation:       deps.Validation,
		mapper:           deps.Mapper,
	}
}

func (h *internalHandler) ReserveStock(ctx context.Context, msg *productv1.ReserveStockRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToReserveStockRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	err := h.inventoryService.ReserveStock(ctx, h.mapper.ToReserveStockInput(req))
	return &emptypb.Empty{}, err
}

func (h *internalHandler) ReleaseStock(ctx context.Context, msg *productv1.ReleaseStockRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToReleaseStockRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	err := h.inventoryService.ReleaseStock(ctx, h.mapper.ToReleaseStockInput(req))
	return &emptypb.Empty{}, err
}

func (h *internalHandler) DeductStock(ctx context.Context, msg *productv1.DeductStockRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeductStockRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	err := h.inventoryService.DeductStock(ctx, h.mapper.ToDeductStockInput(req))
	return &emptypb.Empty{}, err
}

func (h *internalHandler) ReturnStock(ctx context.Context, msg *productv1.ReturnStockRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToReturnStockRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	err := h.inventoryService.ReturnStock(ctx, h.mapper.ToReturnStockInput(req))
	return &emptypb.Empty{}, err
}

// Management handler — InventoryManagementServiceServer

type managementHandler struct {
	productv1.UnimplementedInventoryManagementServiceServer
	inventoryService Service
	validation       *validation.Validation
	mapper           dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) productv1.InventoryManagementServiceServer {
	return &managementHandler{
		inventoryService: deps.InventoryService,
		validation:       deps.Validation,
		mapper:           deps.Mapper,
	}
}

func (h *managementHandler) UpdateStock(ctx context.Context, msg *productv1.UpdateStockRequest) (*productv1.UpdateStockResponse, error) {
	req := h.mapper.ToUpdateStockRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.inventoryService.UpdateStock(ctx, h.mapper.ToUpdateStockInput(req))
	return h.mapper.ToUpdateStockProtoResponse(res), err
}

func (h *managementHandler) SetLowStockThreshold(ctx context.Context, msg *productv1.SetLowStockThresholdRequest) (*productv1.SetLowStockThresholdResponse, error) {
	req := h.mapper.ToSetLowStockThresholdRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.inventoryService.SetLowStockThreshold(ctx, h.mapper.ToSetLowStockThresholdInput(req))
	return h.mapper.ToSetLowStockThresholdProtoResponse(res), err
}

func (h *managementHandler) SetAllowPreOrder(ctx context.Context, msg *productv1.SetAllowPreOrderRequest) (*productv1.SetAllowPreOrderResponse, error) {
	req := h.mapper.ToSetAllowPreOrderRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.inventoryService.SetAllowPreOrder(ctx, h.mapper.ToSetAllowPreOrderInput(req))
	return h.mapper.ToSetAllowPreOrderProtoResponse(res), err
}

func (h *managementHandler) ListLowStockVariants(ctx context.Context, msg *productv1.ListLowStockVariantsRequest) (*productv1.ListLowStockVariantsResponse, error) {
	req := h.mapper.ToListLowStockVariantsRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.inventoryService.ListLowStockVariants(ctx, h.mapper.ToListLowStockVariantsInput(req))
	return h.mapper.ToListLowStockVariantsProtoResponse(res), err
}

func (h *managementHandler) GetStockMovements(ctx context.Context, msg *productv1.GetStockMovementsRequest) (*productv1.GetStockMovementsResponse, error) {
	req := h.mapper.ToGetStockMovementsRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.inventoryService.GetStockMovements(ctx, h.mapper.ToGetStockMovementsInput(req))
	return h.mapper.ToGetStockMovementsProtoResponse(res), err
}
