package v1

import authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:MapStringStringToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToMapStringString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type HandlerMapper interface {
	ToSignInInput(req *SignInRequest) *SignInInput
	ToSignUpInput(req *SignUpRequest) *SignUpInput
	ToSignOutInput(req *SignOutRequest) *SignOutInput
	ToRefreshTokenInput(req *RefreshTokenRequest) *RefreshTokenInput
	ToChangePasswordInput(req *ChangePasswordRequest) *ChangePasswordInput
	ToSendSignUpOtpInput(req *SendSignUpOtpRequest) *SendSignUpOtpInput
	ToGetGoogleAuthUrlInput(req *GetGoogleAuthUrlRequest) *GetGoogleAuthUrlInput
	ToGoogleCallbackInput(req *GoogleCallbackRequest) *GoogleCallbackInput

	ToSignInResponse(res *SignInResult) *SignInResponse
	ToRefreshTokenResponse(res *RefreshTokenResult) *RefreshTokenResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/http/dto:ToPaginationResponse
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTimestamp
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimestampToTimePtr
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToTime
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringToUUID
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:UUIDToString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:MapStringStringToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToMapStringString
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:StringSliceToBytes
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:BytesToStringSlice
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/utils/converter:TimeToTime
type ClientMapper interface {
	ToSignInRequest(input *SignInInput) *authv1.SignInRequest
	// goverter:map Otp Otp
	ToSignUpRequest(input *SignUpInput) *authv1.SignUpRequest
	ToSignOutRequest(input *SignOutInput) *authv1.SignOutRequest
	ToRefreshTokenRequest(input *RefreshTokenInput) *authv1.RefreshTokenRequest
	ToChangePasswordRequest(input *ChangePasswordInput) *authv1.ChangePasswordRequest
	ToSendSignUpOtpRequest(input *SendSignUpOtpInput) *authv1.SendSignUpOtpRequest
	ToGetGoogleAuthUrlRequest(input *GetGoogleAuthUrlInput) *authv1.GetGoogleAuthUrlRequest
	ToGoogleCallbackRequest(input *GoogleCallbackInput) *authv1.GoogleCallbackRequest

	ToSignInResult(res *authv1.SignInResponse) *SignInResult
	ToRefreshTokenResult(res *authv1.RefreshTokenResponse) *RefreshTokenResult
	ToGetGoogleAuthUrlResult(res *authv1.GetGoogleAuthUrlResponse) *GetGoogleAuthUrlResult
	ToGoogleCallbackResult(res *authv1.GoogleCallbackResponse) *GoogleCallbackResult
}
