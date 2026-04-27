package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/tag/v1/dto"
	tagv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/protobuf/types/known/emptypb"
)

type HandlerDeps struct {
	TagService Service

	Validation *validation.Validation
	Mapper     dto.HandlerMapper
}

type handler struct {
	tagv1.UnimplementedTagServiceServer

	tagService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) tagv1.TagServiceServer {
	return &handler{
		tagService: deps.TagService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

type managementHandler struct {
	tagv1.UnimplementedTagManagementServiceServer

	tagService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) tagv1.TagManagementServiceServer {
	return &managementHandler{
		tagService: deps.TagService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *managementHandler) CreateTag(ctx context.Context, msg *tagv1.CreateTagRequest) (*tagv1.CreateTagResponse, error) {
	req := h.mapper.ToCreateTagRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.tagService.CreateTag(ctx, h.mapper.ToCreateTagInput(req))
	return h.mapper.ToCreateTagResponse(res), err
}

func (h *handler) GetTagById(ctx context.Context, msg *tagv1.GetTagByIdRequest) (*tagv1.GetTagByIdResponse, error) {
	req := h.mapper.ToGetTagByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.tagService.GetTagById(ctx, h.mapper.ToGetTagByIdInput(req))
	return h.mapper.ToGetTagByIdResponse(res), err
}

func (h *handler) GetTagBySlug(ctx context.Context, msg *tagv1.GetTagBySlugRequest) (*tagv1.GetTagBySlugResponse, error) {
	req := h.mapper.ToGetTagBySlugRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.tagService.GetTagBySlug(ctx, h.mapper.ToGetTagBySlugInput(req))
	return h.mapper.ToGetTagBySlugResponse(res), err
}

func (h *handler) ListTags(ctx context.Context, msg *tagv1.ListTagsRequest) (*tagv1.ListTagsResponse, error) {
	req := h.mapper.ToListTagsRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.tagService.ListTags(ctx, h.mapper.ToListTagsInput(req))
	return h.mapper.ToListTagsResponse(res), err
}

func (h *managementHandler) UpdateTag(ctx context.Context, msg *tagv1.UpdateTagRequest) (*tagv1.UpdateTagResponse, error) {
	req := h.mapper.ToUpdateTagRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.tagService.UpdateTag(ctx, h.mapper.ToUpdateTagInput(req))
	return h.mapper.ToUpdateTagResponse(res), err
}

func (h *managementHandler) DeleteTag(ctx context.Context, msg *tagv1.DeleteTagRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeleteTagRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	err = h.tagService.DeleteTag(ctx, h.mapper.ToDeleteTagInput(req))
	return &emptypb.Empty{}, err
}

func (h *managementHandler) AddProductTag(ctx context.Context, msg *tagv1.AddProductTagRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToAddProductTagRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	err = h.tagService.AddProductTag(ctx, h.mapper.ToAddProductTagInput(req))
	return &emptypb.Empty{}, err
}

func (h *managementHandler) RemoveProductTag(ctx context.Context, msg *tagv1.RemoveProductTagRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToRemoveProductTagRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	err = h.tagService.RemoveProductTag(ctx, h.mapper.ToRemoveProductTagInput(req))
	return &emptypb.Empty{}, err
}

func (h *handler) ListTagsByProductId(ctx context.Context, msg *tagv1.ListTagsByProductIdRequest) (*tagv1.ListTagsByProductIdResponse, error) {
	req := h.mapper.ToListTagsByProductIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.tagService.ListTagsByProductId(ctx, h.mapper.ToListTagsByProductIdInput(req))
	return h.mapper.ToListTagsByProductIdResponse(res), err
}
