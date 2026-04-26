package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/auth/v1/dto"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"google.golang.org/protobuf/types/known/emptypb"
)

type HandlerDeps struct {
	AuthService Service

	Validation *validation.Validation
	Mapper     dto.HandlerMapper
}

type handler struct {
	authv1.UnimplementedAuthServiceServer

	authService Service

	validation *validation.Validation
	mapper     dto.HandlerMapper
}

func NewHandler(deps HandlerDeps) authv1.AuthServiceServer {
	return &handler{
		authService: deps.AuthService,

		validation: deps.Validation,
		mapper:     deps.Mapper,
	}
}

func (h *handler) SignIn(ctx context.Context, msg *authv1.SignInRequest) (*authv1.SignInResponse, error) {
	req := h.mapper.ToSignInRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.authService.SignIn(ctx, h.mapper.ToSignInInput(req), md)
	return h.mapper.ToSignInResponse(res), err
}

func (h *handler) SignUp(ctx context.Context, msg *authv1.SignUpRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToSignUpRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.authService.SignUp(ctx, h.mapper.ToSignUpInput(req), md)
	return &emptypb.Empty{}, err
}

func (h *handler) SendSignUpOtp(ctx context.Context, msg *authv1.SendSignUpOtpRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToSendSignUpOtpRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.authService.SendSignUpOtp(ctx, h.mapper.ToSendSignUpOtpInput(req), md)
	return &emptypb.Empty{}, err
}

func (h *handler) SignOut(ctx context.Context, msg *authv1.SignOutRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToSignOutRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.authService.SignOut(ctx, h.mapper.ToSignOutInput(req), md)
	return &emptypb.Empty{}, err
}

func (h *handler) RefreshToken(ctx context.Context, msg *authv1.RefreshTokenRequest) (*authv1.RefreshTokenResponse, error) {
	req := h.mapper.ToRefreshTokenRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.authService.RefreshToken(ctx, h.mapper.ToRefreshTokenInput(req), md)
	return h.mapper.ToRefreshTokenResponse(res), err
}

func (h *handler) ChangePassword(ctx context.Context, msg *authv1.ChangePasswordRequest) (*emptypb.Empty, error) {
	req := h.mapper.ToChangePasswordRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	err = h.authService.ChangePassword(ctx, h.mapper.ToChangePasswordInput(req), md)
	return &emptypb.Empty{}, err
}

func (h *handler) GetGoogleAuthUrl(ctx context.Context, msg *authv1.GetGoogleAuthUrlRequest) (*authv1.GetGoogleAuthUrlResponse, error) {
	req := h.mapper.ToGetGoogleAuthUrlRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.authService.GetGoogleAuthUrl(ctx, h.mapper.ToGetGoogleAuthUrlInput(req), md)
	return h.mapper.ToGetGoogleAuthUrlResponse(res), err
}

func (h *handler) GoogleCallback(ctx context.Context, msg *authv1.GoogleCallbackRequest) (*authv1.GoogleCallbackResponse, error) {
	req := h.mapper.ToGoogleCallbackRequest(msg)
	err := h.validation.Parse(ctx, req)
	if err != nil {
		return nil, grpc.HandleValidateErrors(ctx, err)
	}
	md := metadata.GetRequestMetadataFromContext(ctx)
	res, err := h.authService.GoogleCallback(ctx, h.mapper.ToGoogleCallbackInput(req), md)
	return h.mapper.ToGoogleCallbackResponse(res), err
}
