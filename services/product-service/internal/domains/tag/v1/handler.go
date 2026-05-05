package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/tag/v1/dto"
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
	productv1.UnimplementedTagServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) productv1.TagServiceServer {
	return &handler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

type managementHandler struct {
	productv1.UnimplementedTagManagementServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) productv1.TagManagementServiceServer {
	return &managementHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) GetTagById(ctx context.Context, msg *productv1.GetTagByIdRequest) (*productv1.GetTagByIdResponse, error) {
	req := h.mapper.ToGetTagByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetTagById(ctx, h.mapper.ToGetTagByIdInput(req), md)
	return h.mapper.ToGetTagByIdResponse(res), err
}

func (h *handler) GetTagBySlug(ctx context.Context, msg *productv1.GetTagBySlugRequest) (*productv1.GetTagBySlugResponse, error) {
	req := h.mapper.ToGetTagBySlugRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetTagBySlug(ctx, h.mapper.ToGetTagBySlugInput(req), md)
	return h.mapper.ToGetTagBySlugResponse(res), err
}

func (h *handler) ListTags(ctx context.Context, msg *productv1.ListTagsRequest) (*productv1.ListTagsResponse, error) {
	req := h.mapper.ToListTagsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListTags(ctx, h.mapper.ToListTagsInput(req), md)
	return h.mapper.ToListTagsResponse(res), err
}

func (h *handler) ListTagsByProductId(ctx context.Context, msg *productv1.ListTagsByProductIdRequest) (*productv1.ListTagsByProductIdResponse, error) {
	req := h.mapper.ToListTagsByProductIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListTagsByProductId(ctx, h.mapper.ToListTagsByProductIdInput(req), md)
	return h.mapper.ToListTagsByProductIdResponse(res), err
}

func (h *managementHandler) CreateTag(ctx context.Context, msg *productv1.CreateTagRequest) (*productv1.CreateTagResponse, error) {
	req := h.mapper.ToCreateTagRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CreateTag(ctx, h.mapper.ToCreateTagInput(req), md)
	return h.mapper.ToCreateTagResponse(res), err
}

func (h *managementHandler) GetTagById(ctx context.Context, msg *productv1.GetTagByIdRequest) (*productv1.GetTagByIdResponse, error) {
	req := h.mapper.ToGetTagByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetTagById(ctx, h.mapper.ToGetTagByIdInput(req), md)
	return h.mapper.ToGetTagByIdResponse(res), err
}

func (h *managementHandler) GetTagBySlug(ctx context.Context, msg *productv1.GetTagBySlugRequest) (*productv1.GetTagBySlugResponse, error) {
	req := h.mapper.ToGetTagBySlugRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetTagBySlug(ctx, h.mapper.ToGetTagBySlugInput(req), md)
	return h.mapper.ToGetTagBySlugResponse(res), err
}

func (h *managementHandler) ListTags(ctx context.Context, msg *productv1.ListTagsRequest) (*productv1.ListTagsResponse, error) {
	req := h.mapper.ToListTagsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListTags(ctx, h.mapper.ToListTagsInput(req), md)
	return h.mapper.ToListTagsResponse(res), err
}

func (h *managementHandler) UpdateTag(ctx context.Context, msg *productv1.UpdateTagRequest) (*productv1.UpdateTagResponse, error) {
	req := h.mapper.ToUpdateTagRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UpdateTag(ctx, h.mapper.ToUpdateTagInput(req), md)
	return h.mapper.ToUpdateTagResponse(res), err
}

func (h *managementHandler) DeleteTag(ctx context.Context, msg *productv1.DeleteTagRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeleteTagRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.DeleteTag(ctx, h.mapper.ToDeleteTagInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *managementHandler) AddProductTag(ctx context.Context, msg *productv1.AddProductTagRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToAddProductTagRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.AddProductTag(ctx, h.mapper.ToAddProductTagInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *managementHandler) RemoveProductTag(ctx context.Context, msg *productv1.RemoveProductTagRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToRemoveProductTagRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.service.RemoveProductTag(ctx, h.mapper.ToRemoveProductTagInput(req), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
