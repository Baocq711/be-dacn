package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/permission/v1/dto"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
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

type managementHandler struct {
	authv1.UnimplementedPermissionManagementServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) authv1.PermissionManagementServiceServer {
	return &managementHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *managementHandler) ListPermissions(ctx context.Context, msg *authv1.ListPermissionsRequest) (*authv1.ListPermissionsResponse, error) {
	req := h.mapper.ToListPermissionsRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListPermissions(ctx, h.mapper.ToListPermissionsInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToListPermissionsResponse(res), nil
}

func (h *managementHandler) CreatePermission(ctx context.Context, msg *authv1.CreatePermissionRequest) (*authv1.CreatePermissionResponse, error) {
	req := h.mapper.ToCreatePermissionRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CreatePermission(ctx, h.mapper.ToCreatePermissionInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToCreatePermissionResponse(res), nil
}

func (h *managementHandler) GetPermissionById(ctx context.Context, msg *authv1.GetPermissionByIdRequest) (*authv1.GetPermissionByIdResponse, error) {
	req := h.mapper.ToGetPermissionByIdRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetPermissionById(ctx, h.mapper.ToGetPermissionByIdInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToGetPermissionByIdResponse(res), nil
}

func (h *managementHandler) UpdatePermission(ctx context.Context, msg *authv1.UpdatePermissionRequest) (*authv1.UpdatePermissionResponse, error) {
	req := h.mapper.ToUpdatePermissionRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UpdatePermission(ctx, h.mapper.ToUpdatePermissionInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToUpdatePermissionResponse(res), nil
}

func (h *managementHandler) SoftDeletePermission(ctx context.Context, msg *authv1.SoftDeletePermissionRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToSoftDeletePermissionRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	if err := h.service.SoftDeletePermission(ctx, h.mapper.ToSoftDeletePermissionInput(req), md); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *managementHandler) RestorePermission(ctx context.Context, msg *authv1.RestorePermissionRequest) (*authv1.RestorePermissionResponse, error) {
	req := h.mapper.ToRestorePermissionRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.RestorePermission(ctx, h.mapper.ToRestorePermissionInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToRestorePermissionResponse(res), nil
}

type internalHandler struct {
	authv1.UnimplementedPermissionInternalServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewInternalHandler(deps HandlerDeps) authv1.PermissionInternalServiceServer {
	return &internalHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *internalHandler) GetPermissionsByCodes(ctx context.Context, msg *authv1.GetPermissionsByCodesRequest) (*authv1.GetPermissionsByCodesResponse, error) {
	req := h.mapper.ToGetPermissionsByCodesRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetPermissionsByCodes(ctx, h.mapper.ToGetPermissionsByCodesInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToGetPermissionsByCodesResponse(res), nil
}
