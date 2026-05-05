package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/role/v1/dto"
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
	authv1.UnimplementedRoleManagementServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(deps HandlerDeps) authv1.RoleManagementServiceServer {
	return &managementHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *managementHandler) ListRoles(ctx context.Context, msg *authv1.ListRolesRequest) (*authv1.ListRolesResponse, error) {
	req := h.mapper.ToListRolesRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListRoles(ctx, h.mapper.ToListRolesInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToListRolesResponse(res), nil
}

func (h *managementHandler) CreateRole(ctx context.Context, msg *authv1.CreateRoleRequest) (*authv1.CreateRoleResponse, error) {
	req := h.mapper.ToCreateRoleRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CreateRole(ctx, h.mapper.ToCreateRoleInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToCreateRoleResponse(res), nil
}

func (h *managementHandler) GetRoleById(ctx context.Context, msg *authv1.GetRoleByIdRequest) (*authv1.GetRoleByIdResponse, error) {
	req := h.mapper.ToGetRoleByIdRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetRoleById(ctx, h.mapper.ToGetRoleByIdInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToGetRoleByIdResponse(res), nil
}

func (h *managementHandler) UpdateRole(ctx context.Context, msg *authv1.UpdateRoleRequest) (*authv1.UpdateRoleResponse, error) {
	req := h.mapper.ToUpdateRoleRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.UpdateRole(ctx, h.mapper.ToUpdateRoleInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToUpdateRoleResponse(res), nil
}

func (h *managementHandler) SoftDeleteRole(ctx context.Context, msg *authv1.SoftDeleteRoleRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToSoftDeleteRoleRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	if err := h.service.SoftDeleteRole(ctx, h.mapper.ToSoftDeleteRoleInput(req), md); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (h *managementHandler) RestoreRole(ctx context.Context, msg *authv1.RestoreRoleRequest) (*authv1.RestoreRoleResponse, error) {
	req := h.mapper.ToRestoreRoleRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.RestoreRole(ctx, h.mapper.ToRestoreRoleInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToRestoreRoleResponse(res), nil
}

func (h *managementHandler) ReplaceRolePermissions(ctx context.Context, msg *authv1.ReplaceRolePermissionsRequest) (*authv1.ReplaceRolePermissionsResponse, error) {
	req := h.mapper.ToReplaceRolePermissionsRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ReplaceRolePermissions(ctx, h.mapper.ToReplaceRolePermissionsInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToReplaceRolePermissionsResponse(res), nil
}

func (h *managementHandler) ListUsersByRole(ctx context.Context, msg *authv1.ListUsersByRoleRequest) (*authv1.ListUsersByRoleResponse, error) {
	req := h.mapper.ToListUsersByRoleRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListUsersByRole(ctx, h.mapper.ToListUsersByRoleInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToListUsersByRoleResponse(res), nil
}

func (h *managementHandler) AssignUserRole(ctx context.Context, msg *authv1.AssignUserRoleRequest) (*authv1.AssignUserRoleResponse, error) {
	req := h.mapper.ToAssignUserRoleRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.AssignUserRole(ctx, h.mapper.ToAssignUserRoleInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToAssignUserRoleResponse(res), nil
}

type internalHandler struct {
	authv1.UnimplementedRoleInternalServiceServer

	service Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewInternalHandler(deps HandlerDeps) authv1.RoleInternalServiceServer {
	return &internalHandler{
		service: deps.Service,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *internalHandler) GetUserRole(ctx context.Context, msg *authv1.GetUserRoleRequest) (*authv1.GetUserRoleResponse, error) {
	req := h.mapper.ToGetUserRoleRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetUserRole(ctx, h.mapper.ToGetUserRoleInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToGetUserRoleResponse(res), nil
}

func (h *internalHandler) GetRolePermissions(ctx context.Context, msg *authv1.GetRolePermissionsRequest) (*authv1.GetRolePermissionsResponse, error) {
	req := h.mapper.ToGetRolePermissionsRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.GetRolePermissions(ctx, h.mapper.ToGetRolePermissionsInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToGetRolePermissionsResponse(res), nil
}

func (h *internalHandler) CheckRolePermissions(ctx context.Context, msg *authv1.CheckRolePermissionsRequest) (*authv1.CheckRolePermissionsResponse, error) {
	req := h.mapper.ToCheckRolePermissionsRequest(msg)
	if err := h.validation.Parse(ctx, req); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.CheckRolePermissions(ctx, h.mapper.ToCheckRolePermissionsInput(req), md)
	if err != nil {
		return nil, err
	}
	return h.mapper.ToCheckRolePermissionsResponse(res), nil
}
