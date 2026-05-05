package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/flash_sale/v1/dto"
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
	productv1.UnimplementedFlashSaleServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) productv1.FlashSaleServiceServer {
	return &handler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) GetActiveFlashSales(ctx context.Context, _ *emptypb.Empty) (*productv1.GetActiveFlashSalesResponse, error) {
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetActiveFlashSales(ctx, md)
	return h.mapper.ToGetActiveFlashSalesResponse(res), err
}

type internalHandler struct {
	productv1.UnimplementedFlashSaleInternalServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewInternalHandler(deps HandlerDeps) productv1.FlashSaleInternalServiceServer {
	return &internalHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *internalHandler) GetFlashSalePrices(ctx context.Context, msg *productv1.GetFlashSalePricesRequest) (*productv1.GetFlashSalePricesResponse, error) {
	req := h.mapper.ToGetFlashSalePricesRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetFlashSalePrices(ctx, h.mapper.ToGetFlashSalePricesInput(req), md)
	return h.mapper.ToGetFlashSalePricesResponse(res), err
}

func (h *internalHandler) IncrementFlashSaleItemSoldCount(ctx context.Context, msg *productv1.IncrementFlashSaleItemSoldCountRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToIncrementFlashSaleItemSoldCountRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.IncrementFlashSaleItemSoldCount(ctx, h.mapper.ToIncrementFlashSaleItemSoldCountInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

type managementHandler struct {
	productv1.UnimplementedFlashSaleManagementServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) productv1.FlashSaleManagementServiceServer {
	return &managementHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *managementHandler) CreateFlashSale(ctx context.Context, msg *productv1.CreateFlashSaleRequest) (*productv1.CreateFlashSaleResponse, error) {
	req := h.mapper.ToCreateFlashSaleRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CreateFlashSale(ctx, h.mapper.ToCreateFlashSaleInput(req), md)
	return h.mapper.ToCreateFlashSaleResponse(res), err
}

func (h *managementHandler) UpdateFlashSale(ctx context.Context, msg *productv1.UpdateFlashSaleRequest) (*productv1.UpdateFlashSaleResponse, error) {
	req := h.mapper.ToUpdateFlashSaleRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UpdateFlashSale(ctx, h.mapper.ToUpdateFlashSaleInput(req), md)
	return h.mapper.ToUpdateFlashSaleResponse(res), err
}

func (h *managementHandler) GetFlashSaleById(ctx context.Context, msg *productv1.GetFlashSaleByIdRequest) (*productv1.GetFlashSaleByIdResponse, error) {
	req := h.mapper.ToGetFlashSaleByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetFlashSaleById(ctx, h.mapper.ToGetFlashSaleByIdInput(req), md)
	return h.mapper.ToGetFlashSaleByIdResponse(res), err
}

func (h *managementHandler) ListFlashSales(ctx context.Context, msg *productv1.ListFlashSalesRequest) (*productv1.ListFlashSalesResponse, error) {
	req := h.mapper.ToListFlashSalesRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListFlashSales(ctx, h.mapper.ToListFlashSalesInput(req), md)
	return h.mapper.ToListFlashSalesResponse(res), err
}

func (h *managementHandler) DeleteFlashSale(ctx context.Context, msg *productv1.DeleteFlashSaleRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeleteFlashSaleRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.DeleteFlashSale(ctx, h.mapper.ToDeleteFlashSaleInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
