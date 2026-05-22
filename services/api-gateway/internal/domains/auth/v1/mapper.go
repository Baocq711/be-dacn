package v1

import authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type HandlerMapper interface {
	// goverter:autoMap Body
	ToSignInInput(*SignInRequest) *SignInInput
	// goverter:autoMap Body
	ToSignUpInput(*SignUpRequest) *SignUpInput
	// goverter:autoMap Cookie
	ToSignOutInput(*SignOutRequest) *SignOutInput
	// goverter:autoMap Cookie
	ToRefreshTokenInput(*RefreshTokenRequest) *RefreshTokenInput
	// goverter:autoMap Body
	ToChangePasswordInput(*ChangePasswordRequest) *ChangePasswordInput
	// goverter:autoMap Body
	ToSendSignUpOtpInput(*SendSignUpOtpRequest) *SendSignUpOtpInput
	// goverter:autoMap Body
	ToForgotPasswordInput(*ForgotPasswordRequest) *ForgotPasswordInput
	// goverter:autoMap Body
	ToResetPasswordInput(*ResetPasswordRequest) *ResetPasswordInput
	// goverter:autoMap Query
	ToGetGoogleAuthUrlInput(*GetGoogleAuthUrlRequest) *GetGoogleAuthUrlInput
	// goverter:autoMap Query
	ToGoogleCallbackInput(*GoogleCallbackRequest) *GoogleCallbackInput

	ToSignInResponse(*SignInResult) *SignInResponse
	ToRefreshTokenResponse(*RefreshTokenResult) *RefreshTokenResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type ClientMapper interface {
	ToSignInRequest(*SignInInput) *authv1.SignInRequest
	ToSignUpRequest(*SignUpInput) *authv1.SignUpRequest
	ToSignOutRequest(*SignOutInput) *authv1.SignOutRequest
	ToRefreshTokenRequest(*RefreshTokenInput) *authv1.RefreshTokenRequest
	ToChangePasswordRequest(*ChangePasswordInput) *authv1.ChangePasswordRequest
	ToSendSignUpOtpRequest(*SendSignUpOtpInput) *authv1.SendSignUpOtpRequest
	ToSendForgotPasswordOtpRequest(*ForgotPasswordInput) *authv1.SendForgotPasswordOtpRequest
	ToResetPasswordRequest(*ResetPasswordInput) *authv1.ResetPasswordRequest
	ToGetGoogleAuthUrlRequest(*GetGoogleAuthUrlInput) *authv1.GetGoogleAuthUrlRequest
	ToGoogleCallbackRequest(*GoogleCallbackInput) *authv1.GoogleCallbackRequest

	ToSignInResult(*authv1.SignInResponse) *SignInResult
	ToRefreshTokenResult(*authv1.RefreshTokenResponse) *RefreshTokenResult
	ToGetGoogleAuthUrlResult(*authv1.GetGoogleAuthUrlResponse) *GetGoogleAuthUrlResult
	ToGoogleCallbackResult(*authv1.GoogleCallbackResponse) *GoogleCallbackResult
}
