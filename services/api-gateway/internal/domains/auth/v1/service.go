package v1

import "context"

type Service interface {
	SignIn(ctx context.Context, req *SignInInput) (*SignInResult, error)
	SignUp(ctx context.Context, req *SignUpInput) error
	SendSignUpOtp(ctx context.Context, req *SendSignUpOtpInput) error
	ForgotPassword(ctx context.Context, req *ForgotPasswordInput) error
	ResetPassword(ctx context.Context, req *ResetPasswordInput) error
	SignOut(ctx context.Context, req *SignOutInput) error
	RefreshToken(ctx context.Context, req *RefreshTokenInput) (*RefreshTokenResult, error)
	ChangePassword(ctx context.Context, req *ChangePasswordInput) error
	GetGoogleAuthUrl(ctx context.Context, req *GetGoogleAuthUrlInput) (*GetGoogleAuthUrlResult, error)
	GoogleCallback(ctx context.Context, req *GoogleCallbackInput) (*GoogleCallbackResult, error)
}

type service struct {
	client Client
}

type ServiceDeps struct {
	Client Client
}

func NewService(deps ServiceDeps) Service {
	return &service{
		client: deps.Client,
	}
}

func (s *service) SignIn(ctx context.Context, req *SignInInput) (*SignInResult, error) {
	return s.client.SignIn(ctx, req)
}

func (s *service) SignUp(ctx context.Context, req *SignUpInput) error {
	return s.client.SignUp(ctx, req)
}

func (s *service) SendSignUpOtp(ctx context.Context, req *SendSignUpOtpInput) error {
	return s.client.SendSignUpOtp(ctx, req)
}

func (s *service) ForgotPassword(ctx context.Context, req *ForgotPasswordInput) error {
	return s.client.ForgotPassword(ctx, req)
}

func (s *service) ResetPassword(ctx context.Context, req *ResetPasswordInput) error {
	return s.client.ResetPassword(ctx, req)
}

func (s *service) SignOut(ctx context.Context, req *SignOutInput) error {
	return s.client.SignOut(ctx, req)
}

func (s *service) RefreshToken(ctx context.Context, req *RefreshTokenInput) (*RefreshTokenResult, error) {
	return s.client.RefreshToken(ctx, req)
}

func (s *service) ChangePassword(ctx context.Context, req *ChangePasswordInput) error {
	return s.client.ChangePassword(ctx, req)
}

func (s *service) GetGoogleAuthUrl(ctx context.Context, req *GetGoogleAuthUrlInput) (*GetGoogleAuthUrlResult, error) {
	return s.client.GetGoogleAuthUrl(ctx, req)
}

func (s *service) GoogleCallback(ctx context.Context, req *GoogleCallbackInput) (*GoogleCallbackResult, error) {
	return s.client.GoogleCallback(ctx, req)
}
