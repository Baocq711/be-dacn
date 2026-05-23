package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/dto"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/protobuf/types/known/emptypb"
)

type managementHandler struct {
	authv1.UnimplementedUserManagementServiceServer
	service    Service
	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewManagementHandler(service Service, validation *validation.Validation, mapper dto.HandlerMapper) authv1.UserManagementServiceServer {
	return &managementHandler{
		service:    service,
		validation: validation,
		mapper:     mapper,
	}
}

func (h *managementHandler) ListUsers(ctx context.Context, req *authv1.ListUsersRequest) (*authv1.ListUsersResponse, error) {
	request := h.mapper.ToListUsersRequest(req)
	if err := h.validation.Parse(ctx, request); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.ListUsers(ctx, h.mapper.ToListUsersInput(request), md)
	if err != nil {
		return nil, err
	}

	return h.mapper.ToListUsersResponse(res), nil
}

func (h *managementHandler) GetUserById(ctx context.Context, req *authv1.GetUserByIdRequest) (*authv1.GetUserByIdResponse, error) {
	request := h.mapper.ToGetUserByIdRequest(req)
	if err := h.validation.Parse(ctx, request); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.AdminGetUserById(ctx, h.mapper.ToAdminGetUserByIdInput(request), md)
	if err != nil {
		return nil, err
	}

	return h.mapper.ToGetUserByIdResponse(res), nil
}

func (h *managementHandler) UpdateUserById(ctx context.Context, req *authv1.UpdateUserByIdRequest) (*authv1.UpdateUserByIdResponse, error) {
	request := h.mapper.ToUpdateUserByIdRequest(req)
	if err := h.validation.Parse(ctx, request); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.AdminUpdateUserById(ctx, h.mapper.ToAdminUpdateUserByIdInput(request), md)
	if err != nil {
		return nil, err
	}

	return h.mapper.ToUpdateUserByIdResponse(res), nil
}

func (h *managementHandler) CreateUserByAdmin(ctx context.Context, req *authv1.CreateUserByAdminRequest) (*authv1.CreateUserByAdminResponse, error) {
	request := h.mapper.ToCreateUserByAdminRequest(req)
	if err := h.validation.Parse(ctx, request); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.service.AdminCreateUser(ctx, h.mapper.ToAdminCreateUserInput(request), md)
	if err != nil {
		return nil, err
	}

	return h.mapper.ToCreateUserByAdminResponse(res), nil
}

func (h *managementHandler) DeleteUserById(ctx context.Context, req *authv1.DeleteUserByIdRequest) (*emptypb.Empty, error) {
	request := h.mapper.ToDeleteUserByIdRequest(req)
	if err := h.validation.Parse(ctx, request); err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}

	md := metadata.GetRequestMetadataFromContext(ctx)
	err := h.service.DeleteUser(ctx, h.mapper.ToDeleteUserInput(request), md)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
