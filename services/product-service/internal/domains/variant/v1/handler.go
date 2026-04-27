package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/variant/v1/dto"
	variantv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/protobuf/types/known/emptypb"
)

type HandlerDeps struct {
	VariantService Service

	Validation *validation.Validation
	Mapper     dto.HandlerMapper
}

type handler struct {
	variantv1.UnimplementedVariantServiceServer

	variantService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) variantv1.VariantServiceServer {
	return &handler{
		variantService: deps.VariantService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

type managementHandler struct {
	variantv1.UnimplementedVariantManagementServiceServer

	variantService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) variantv1.VariantManagementServiceServer {
	return &managementHandler{
		variantService: deps.VariantService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

type internalHandler struct {
	variantv1.UnimplementedVariantInternalServiceServer

	variantService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewInternalHandler(deps HandlerDeps) variantv1.VariantInternalServiceServer {
	return &internalHandler{
		variantService: deps.VariantService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *managementHandler) CreateVariant(ctx context.Context, msg *variantv1.CreateVariantRequest) (*variantv1.CreateVariantResponse, error) {
	req := h.mapper.ToCreateVariantRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.variantService.CreateVariant(ctx, h.mapper.ToCreateVariantInput(req))
	return h.mapper.ToCreateVariantResponse(res), err
}

func (h *handler) GetVariantById(ctx context.Context, msg *variantv1.GetVariantByIdRequest) (*variantv1.GetVariantByIdResponse, error) {
	req := h.mapper.ToGetVariantByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.variantService.GetVariantById(ctx, h.mapper.ToGetVariantByIdInput(req))
	return h.mapper.ToGetVariantByIdResponse(res), err
}

func (h *handler) GetVariantBySku(ctx context.Context, msg *variantv1.GetVariantBySkuRequest) (*variantv1.GetVariantBySkuResponse, error) {
	req := h.mapper.ToGetVariantBySkuRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.variantService.GetVariantBySku(ctx, h.mapper.ToGetVariantBySkuInput(req))
	return h.mapper.ToGetVariantBySkuResponse(res), err
}

func (h *handler) ListVariantsByProductId(ctx context.Context, msg *variantv1.ListVariantsByProductIdRequest) (*variantv1.ListVariantsResponse, error) {
	req := h.mapper.ToListVariantsByProductIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.variantService.ListVariantsByProductId(ctx, h.mapper.ToListVariantsByProductIdInput(req))
	return h.mapper.ToListVariantsResponse(res), err
}

func (h *managementHandler) UpdateVariant(ctx context.Context, msg *variantv1.UpdateVariantRequest) (*variantv1.UpdateVariantResponse, error) {
	req := h.mapper.ToUpdateVariantRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.variantService.UpdateVariant(ctx, h.mapper.ToUpdateVariantInput(req))
	return h.mapper.ToUpdateVariantResponse(res), err
}

func (h *managementHandler) DeleteVariant(ctx context.Context, msg *variantv1.DeleteVariantRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeleteVariantRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	err = h.variantService.DeleteVariant(ctx, h.mapper.ToDeleteVariantInput(req))
	return &emptypb.Empty{}, err
}

func (h *internalHandler) GetVariantsByIds(ctx context.Context, msg *variantv1.GetVariantsByIdsRequest) (*variantv1.GetVariantsByIdsResponse, error) {
	req := h.mapper.ToGetVariantsByIdsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.variantService.GetVariantsByIds(ctx, h.mapper.ToGetVariantsByIdsInput(req))
	return h.mapper.ToGetVariantsByIdsResponse(res), err
}
