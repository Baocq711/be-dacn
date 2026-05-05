package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/variant/v1/dto"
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
	productv1.UnimplementedVariantServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) productv1.VariantServiceServer {
	return &handler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

type managementHandler struct {
	productv1.UnimplementedVariantManagementServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) productv1.VariantManagementServiceServer {
	return &managementHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

type internalHandler struct {
	productv1.UnimplementedVariantInternalServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewInternalHandler(deps HandlerDeps) productv1.VariantInternalServiceServer {
	return &internalHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) GetVariantById(ctx context.Context, msg *productv1.GetVariantByIdRequest) (*productv1.GetVariantByIdResponse, error) {
	req := h.mapper.ToGetVariantByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetVariantById(ctx, h.mapper.ToGetVariantByIdInput(req), md)
	return h.mapper.ToGetVariantByIdResponse(res), err
}

func (h *handler) GetVariantBySku(ctx context.Context, msg *productv1.GetVariantBySkuRequest) (*productv1.GetVariantBySkuResponse, error) {
	req := h.mapper.ToGetVariantBySkuRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetVariantBySku(ctx, h.mapper.ToGetVariantBySkuInput(req), md)
	return h.mapper.ToGetVariantBySkuResponse(res), err
}

func (h *handler) ListVariantsByProductId(ctx context.Context, msg *productv1.ListVariantsByProductIdRequest) (*productv1.ListVariantsByProductIdResponse, error) {
	req := h.mapper.ToListVariantsByProductIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListVariantsByProductId(ctx, h.mapper.ToListVariantsByProductIdInput(req), md)
	return h.mapper.ToListVariantsByProductIdResponse(res), err
}

func (h *managementHandler) CreateVariant(ctx context.Context, msg *productv1.CreateVariantRequest) (*productv1.CreateVariantResponse, error) {
	req := h.mapper.ToCreateVariantRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CreateVariant(ctx, h.mapper.ToCreateVariantInput(req), md)
	return h.mapper.ToCreateVariantResponse(res), err
}

func (h *managementHandler) GetVariantById(ctx context.Context, msg *productv1.GetVariantByIdRequest) (*productv1.GetVariantByIdResponse, error) {
	req := h.mapper.ToGetVariantByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetVariantById(ctx, h.mapper.ToGetVariantByIdInput(req), md)
	return h.mapper.ToGetVariantByIdResponse(res), err
}

func (h *managementHandler) GetVariantBySku(ctx context.Context, msg *productv1.GetVariantBySkuRequest) (*productv1.GetVariantBySkuResponse, error) {
	req := h.mapper.ToGetVariantBySkuRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetVariantBySku(ctx, h.mapper.ToGetVariantBySkuInput(req), md)
	return h.mapper.ToGetVariantBySkuResponse(res), err
}

func (h *managementHandler) ListVariantsByProductId(ctx context.Context, msg *productv1.ListVariantsByProductIdRequest) (*productv1.ListVariantsByProductIdResponse, error) {
	req := h.mapper.ToListVariantsByProductIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListVariantsByProductId(ctx, h.mapper.ToListVariantsByProductIdInput(req), md)
	return h.mapper.ToListVariantsByProductIdResponse(res), err
}

func (h *managementHandler) UpdateVariant(ctx context.Context, msg *productv1.UpdateVariantRequest) (*productv1.UpdateVariantResponse, error) {
	req := h.mapper.ToUpdateVariantRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UpdateVariant(ctx, h.mapper.ToUpdateVariantInput(req), md)
	return h.mapper.ToUpdateVariantResponse(res), err
}

func (h *managementHandler) DeleteVariant(ctx context.Context, msg *productv1.DeleteVariantRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeleteVariantRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.DeleteVariant(ctx, h.mapper.ToDeleteVariantInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *internalHandler) GetVariantsByIds(ctx context.Context, msg *productv1.GetVariantsByIdsRequest) (*productv1.GetVariantsByIdsResponse, error) {
	req := h.mapper.ToGetVariantsByIdsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetVariantsByIds(ctx, h.mapper.ToGetVariantsByIdsInput(req), md)
	return h.mapper.ToGetVariantsByIdsResponse(res), err
}
