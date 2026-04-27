package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/bulk_discount/v1/dto"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/protobuf/types/known/emptypb"
)

type HandlerDeps struct {
	BulkDiscountService Service

	Validation *validation.Validation
	Mapper     dto.HandlerMapper
}

// Public handler - BulkDiscountServiceServer
type handler struct {
	productv1.UnimplementedBulkDiscountServiceServer

	bulkDiscountService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) productv1.BulkDiscountServiceServer {
	return &handler{
		bulkDiscountService: deps.BulkDiscountService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) GetBulkDiscountTiersForProduct(ctx context.Context, msg *productv1.GetBulkDiscountTiersForProductRequest) (*productv1.GetBulkDiscountTiersForProductResponse, error) {
	req := h.mapper.ToGetBulkDiscountTiersForProductRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.bulkDiscountService.GetBulkDiscountTiersForProduct(ctx, h.mapper.ToGetBulkDiscountTiersForProductInput(req))
	return h.mapper.ToGetBulkDiscountTiersForProductResponse(res), err
}

// Internal handler - BulkDiscountInternalServiceServer
type internalHandler struct {
	productv1.UnimplementedBulkDiscountInternalServiceServer

	bulkDiscountService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewInternalHandler(deps HandlerDeps) productv1.BulkDiscountInternalServiceServer {
	return &internalHandler{
		bulkDiscountService: deps.BulkDiscountService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *internalHandler) CalculateBulkDiscount(ctx context.Context, msg *productv1.CalculateBulkDiscountRequest) (*productv1.CalculateBulkDiscountResponse, error) {
	req := h.mapper.ToCalculateBulkDiscountRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.bulkDiscountService.CalculateBulkDiscount(ctx, h.mapper.ToCalculateBulkDiscountInput(req))
	return h.mapper.ToCalculateBulkDiscountResponse(res), err
}

// Admin handler - BulkDiscountManagementServiceServer
type managementHandler struct {
	productv1.UnimplementedBulkDiscountManagementServiceServer

	bulkDiscountService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) productv1.BulkDiscountManagementServiceServer {
	return &managementHandler{
		bulkDiscountService: deps.BulkDiscountService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *managementHandler) CreateBulkDiscountTier(ctx context.Context, msg *productv1.CreateBulkDiscountTierRequest) (*productv1.CreateBulkDiscountTierResponse, error) {
	req := h.mapper.ToCreateBulkDiscountTierRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.bulkDiscountService.CreateBulkDiscountTier(ctx, h.mapper.ToCreateBulkDiscountTierInput(req))
	return h.mapper.ToCreateBulkDiscountTierResponse(res), err
}

func (h *managementHandler) UpdateBulkDiscountTier(ctx context.Context, msg *productv1.UpdateBulkDiscountTierRequest) (*productv1.UpdateBulkDiscountTierResponse, error) {
	req := h.mapper.ToUpdateBulkDiscountTierRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.bulkDiscountService.UpdateBulkDiscountTier(ctx, h.mapper.ToUpdateBulkDiscountTierInput(req))
	return h.mapper.ToUpdateBulkDiscountTierResponse(res), err
}

func (h *managementHandler) GetBulkDiscountTierById(ctx context.Context, msg *productv1.GetBulkDiscountTierByIdRequest) (*productv1.GetBulkDiscountTierByIdResponse, error) {
	req := h.mapper.ToGetBulkDiscountTierByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.bulkDiscountService.GetBulkDiscountTierById(ctx, h.mapper.ToGetBulkDiscountTierByIdInput(req))
	return h.mapper.ToGetBulkDiscountTierByIdResponse(res), err
}

func (h *managementHandler) ListBulkDiscountTiers(ctx context.Context, msg *productv1.ListBulkDiscountTiersRequest) (*productv1.ListBulkDiscountTiersResponse, error) {
	req := h.mapper.ToListBulkDiscountTiersRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.bulkDiscountService.ListBulkDiscountTiers(ctx, h.mapper.ToListBulkDiscountTiersInput(req))
	return h.mapper.ToListBulkDiscountTiersResponse(res), err
}

func (h *managementHandler) DeleteBulkDiscountTier(ctx context.Context, msg *productv1.DeleteBulkDiscountTierRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeleteBulkDiscountTierRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	err = h.bulkDiscountService.DeleteBulkDiscountTier(ctx, h.mapper.ToDeleteBulkDiscountTierInput(req))
	return &emptypb.Empty{}, err
}
