package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/product/v1/dto"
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
	productv1.UnimplementedProductServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) productv1.ProductServiceServer {
	return &handler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

type managementHandler struct {
	productv1.UnimplementedProductManagementServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) productv1.ProductManagementServiceServer {
	return &managementHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

type internalHandler struct {
	productv1.UnimplementedProductInternalServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewInternalHandler(deps HandlerDeps) productv1.ProductInternalServiceServer {
	return &internalHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *managementHandler) CreateProduct(ctx context.Context, msg *productv1.CreateProductRequest) (*productv1.CreateProductResponse, error) {
	req := h.mapper.ToCreateProductRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CreateProduct(ctx, h.mapper.ToCreateProductInput(req), md)
	return h.mapper.ToCreateProductResponse(res), err
}

func (h *handler) ListProducts(ctx context.Context, msg *productv1.GetAllProductRequest) (*productv1.GetAllProductResponse, error) {
	req := h.mapper.ToGetAllProductRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetAllProducts(ctx, h.mapper.ToGetAllProductInput(req), md)
	return h.mapper.ToGetAllProductResponse(res), err
}

func (h *handler) GetProductById(ctx context.Context, msg *productv1.GetProductByIdRequest) (*productv1.GetProductByIdResponse, error) {
	req := h.mapper.ToGetProductByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetProductById(ctx, h.mapper.ToGetProductByIdInput(req), md)
	return h.mapper.ToGetProductByIdResponse(res), err
}

func (h *handler) GetProductBySlug(ctx context.Context, msg *productv1.GetProductBySlugRequest) (*productv1.GetProductBySlugResponse, error) {
	req := h.mapper.ToGetProductBySlugRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetProductBySlug(ctx, h.mapper.ToGetProductBySlugInput(req), md)
	return h.mapper.ToGetProductBySlugResponse(res), err
}

func (h *managementHandler) UpdateProduct(ctx context.Context, msg *productv1.UpdateProductRequest) (*productv1.UpdateProductResponse, error) {
	req := h.mapper.ToUpdateProductRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UpdateProduct(ctx, h.mapper.ToUpdateProductInput(req), md)
	return h.mapper.ToUpdateProductResponse(res), err
}

func (h *managementHandler) DeleteProduct(ctx context.Context, msg *productv1.DeleteProductRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeleteProductRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.DeleteProduct(ctx, h.mapper.ToDeleteProductInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *internalHandler) GetProductsByIds(ctx context.Context, msg *productv1.GetProductsByIdsRequest) (*productv1.GetProductsByIdsResponse, error) {
	req := h.mapper.ToGetProductsByIdsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetProductsByIds(ctx, h.mapper.ToGetProductsByIdsInput(req), md)
	return h.mapper.ToGetProductsByIdsResponse(res), err
}

func (h *handler) VirtualTryOn(ctx context.Context, msg *productv1.VirtualTryOnRequest) (*productv1.VirtualTryOnResponse, error) {
	req := h.mapper.ToVirtualTryOnRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.VirtualTryOn(ctx, h.mapper.ToVirtualTryOnInput(req), md)
	return h.mapper.ToVirtualTryOnResponse(res), err
}

func (h *handler) SearchProducts(ctx context.Context, msg *productv1.SearchProductsRequest) (*productv1.SearchProductsResponse, error) {
	req := h.mapper.ToSearchProductsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.SearchProducts(ctx, h.mapper.ToSearchProductsInput(req), md)
	return h.mapper.ToSearchProductsResponse(res), err
}

func (h *handler) AutocompleteProducts(ctx context.Context, msg *productv1.AutocompleteProductsRequest) (*productv1.AutocompleteProductsResponse, error) {
	req := h.mapper.ToAutocompleteProductsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.AutocompleteProducts(ctx, h.mapper.ToAutocompleteProductsInput(req), md)
	return h.mapper.ToAutocompleteProductsResponse(res), err
}
