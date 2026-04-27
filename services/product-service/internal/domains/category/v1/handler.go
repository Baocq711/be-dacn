package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/category/v1/dto"
	productv1 "github.com/Baocq711/be-dacn/shared/pb/product/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/protobuf/types/known/emptypb"
)

type HandlerDeps struct {
	CategoryService Service

	Validation *validation.Validation
	Mapper     dto.HandlerMapper
}

type handler struct {
	productv1.UnimplementedCategoryServiceServer

	categoryService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) productv1.CategoryServiceServer {
	return &handler{
		categoryService: deps.CategoryService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

type managementHandler struct {
	productv1.UnimplementedCategoryManagementServiceServer

	categoryService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) productv1.CategoryManagementServiceServer {
	return &managementHandler{
		categoryService: deps.CategoryService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *managementHandler) CreateCategory(ctx context.Context, msg *productv1.CreateCategoryRequest) (*productv1.CreateCategoryResponse, error) {
	req := h.mapper.ToCreateCategoryRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.categoryService.CreateCategory(ctx, h.mapper.ToCreateCategoryInput(req))
	return h.mapper.ToCreateCategoryResponse(res), err
}

func (h *managementHandler) GetCategoryById(ctx context.Context, msg *productv1.CategoryManagementServiceGetCategoryByIdRequest) (*productv1.CategoryManagementServiceGetCategoryByIdResponse, error) {
	req := h.mapper.ToManagementGetCategoryByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.categoryService.GetCategoryById(ctx, h.mapper.ToGetCategoryByIdInput(req))
	return h.mapper.ToCategoryManagementServiceGetCategoryByIdResponse(res), err
}

func (h *managementHandler) GetCategoryBySlug(ctx context.Context, msg *productv1.CategoryManagementServiceGetCategoryBySlugRequest) (*productv1.CategoryManagementServiceGetCategoryBySlugResponse, error) {
	req := h.mapper.ToManagementGetCategoryBySlugRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.categoryService.GetCategoryBySlug(ctx, h.mapper.ToGetCategoryBySlugInput(req))
	return h.mapper.ToCategoryManagementServiceGetCategoryBySlugResponse(res), err
}

func (h *managementHandler) ListCategories(ctx context.Context, msg *productv1.CategoryManagementServiceListCategoriesRequest) (*productv1.CategoryManagementServiceListCategoriesResponse, error) {
	req := h.mapper.ToManagementListCategoriesRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.categoryService.ListCategories(ctx, h.mapper.ToListCategoriesInput(req))
	return h.mapper.ToCategoryManagementServiceListCategoriesResponse(res), err
}

func (h *handler) GetCategoryById(ctx context.Context, msg *productv1.CategoryServiceGetCategoryByIdRequest) (*productv1.CategoryServiceGetCategoryByIdResponse, error) {
	req := h.mapper.ToGetCategoryByIdRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.categoryService.GetCategoryById(ctx, h.mapper.ToGetCategoryByIdInput(req))
	return h.mapper.ToCategoryServiceGetCategoryByIdResponse(res), err
}

func (h *handler) GetCategoryBySlug(ctx context.Context, msg *productv1.CategoryServiceGetCategoryBySlugRequest) (*productv1.CategoryServiceGetCategoryBySlugResponse, error) {
	req := h.mapper.ToGetCategoryBySlugRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.categoryService.GetCategoryBySlug(ctx, h.mapper.ToGetCategoryBySlugInput(req))
	return h.mapper.ToCategoryServiceGetCategoryBySlugResponse(res), err
}

func (h *handler) ListCategories(ctx context.Context, msg *productv1.CategoryServiceListCategoriesRequest) (*productv1.CategoryServiceListCategoriesResponse, error) {
	req := h.mapper.ToListCategoriesRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.categoryService.ListCategories(ctx, h.mapper.ToListCategoriesInput(req))
	return h.mapper.ToCategoryServiceListCategoriesResponse(res), err
}

func (h *managementHandler) UpdateCategory(ctx context.Context, msg *productv1.UpdateCategoryRequest) (*productv1.UpdateCategoryResponse, error) {
	req := h.mapper.ToUpdateCategoryRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	res, err := h.categoryService.UpdateCategory(ctx, h.mapper.ToUpdateCategoryInput(req))
	return h.mapper.ToUpdateCategoryResponse(res), err
}

func (h *managementHandler) DeleteCategory(ctx context.Context, msg *productv1.DeleteCategoryRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToDeleteCategoryRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	err = h.categoryService.DeleteCategory(ctx, h.mapper.ToDeleteCategoryInput(req))
	return &emptypb.Empty{}, err
}
