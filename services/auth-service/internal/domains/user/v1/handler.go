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

type HandlerDeps struct {
	UserService Service

	Validation *validation.Validation
	Mapper     dto.HandlerMapper
}

type handler struct {
	authv1.UnimplementedUserServiceServer

	userService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) authv1.UserServiceServer {
	return &handler{
		userService: deps.UserService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) GetMe(ctx context.Context, msg *emptypb.Empty) (*authv1.GetMeResponse, error) {
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.userService.GetMe(ctx, md)
	return h.mapper.ToGetMeResponse(res), err
}

func (h *handler) GetMyPermissions(ctx context.Context, msg *emptypb.Empty) (*authv1.GetMyPermissionsResponse, error) {
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.userService.GetMyPermissions(ctx, md)
	if err != nil {
		return nil, err
	}
	return &authv1.GetMyPermissionsResponse{Permissions: res.Permissions}, nil
}

func (h *handler) UpdateMe(ctx context.Context, msg *authv1.UpdateMeRequest) (*authv1.UpdateMeResponse, error) {
	req := h.mapper.ToUpdateMeRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.userService.UpdateMe(ctx, h.mapper.ToUpdateMeInput(req), md)
	return h.mapper.ToUpdateMeResponse(res), err
}

func (h *handler) UploadAvatar(ctx context.Context, msg *authv1.UploadAvatarRequest) (*authv1.UploadAvatarResponse, error) {
	req := h.mapper.ToUploadAvatarRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.userService.UploadAvatar(ctx, h.mapper.ToUploadAvatarInput(req), md)
	return h.mapper.ToUploadAvatarResponse(res), err
}
