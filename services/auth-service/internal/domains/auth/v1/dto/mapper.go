package dto

import (
	sqlc "github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
)

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationResponse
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
	ToSignInRequest(*authv1.SignInRequest) *SignInRequest
	ToSignUpRequest(*authv1.SignUpRequest) *SignUpRequest
	ToSendSignUpOtpRequest(*authv1.SendSignUpOtpRequest) *SendSignUpOtpRequest
	ToSendForgotPasswordOtpRequest(*authv1.SendForgotPasswordOtpRequest) *SendForgotPasswordOtpRequest
	ToResetPasswordRequest(*authv1.ResetPasswordRequest) *ResetPasswordRequest
	ToSignOutRequest(*authv1.SignOutRequest) *SignOutRequest
	ToRefreshTokenRequest(*authv1.RefreshTokenRequest) *RefreshTokenRequest
	ToChangePasswordRequest(*authv1.ChangePasswordRequest) *ChangePasswordRequest
	ToGetGoogleAuthUrlRequest(*authv1.GetGoogleAuthUrlRequest) *GetGoogleAuthUrlRequest
	ToGoogleCallbackRequest(*authv1.GoogleCallbackRequest) *GoogleCallbackRequest

	ToSignInInput(*SignInRequest) *SignInInput
	ToSignUpInput(*SignUpRequest) *SignUpInput
	ToSendSignUpOtpInput(*SendSignUpOtpRequest) *SendSignUpOtpInput
	ToSendForgotPasswordOtpInput(*SendForgotPasswordOtpRequest) *SendForgotPasswordOtpInput
	ToResetPasswordInput(*ResetPasswordRequest) *ResetPasswordInput
	ToSignOutInput(*SignOutRequest) *SignOutInput
	ToRefreshTokenInput(*RefreshTokenRequest) *RefreshTokenInput
	ToChangePasswordInput(*ChangePasswordRequest) *ChangePasswordInput
	ToGetGoogleAuthUrlInput(*GetGoogleAuthUrlRequest) *GetGoogleAuthUrlInput
	ToGoogleCallbackInput(*GoogleCallbackRequest) *GoogleCallbackInput

	ToSignInResponse(*SignInResponse) *authv1.SignInResponse
	ToRefreshTokenResponse(*RefreshTokenResponse) *authv1.RefreshTokenResponse
	ToGetGoogleAuthUrlResponse(*GetGoogleAuthUrlResponse) *authv1.GetGoogleAuthUrlResponse
	ToGoogleCallbackResponse(*GoogleCallbackResponse) *authv1.GoogleCallbackResponse
}

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationRequest
// goverter:extend github.com/Baocq711/be-dacn/shared/pkg/grpc/dto:ToPaginationResponse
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
type RepositoryMapper interface {
	ToCreateAuthParams(*CreateAuthParams) *sqlc.CreateAuthParams
	ToGetAuthByEmailParams(*GetAuthByEmailParams) *sqlc.GetAuthByEmailParams
	ToGetAuthByIdParams(*GetAuthByIdParams) *sqlc.GetAuthByIdParams
	ToGetPasswordHashByUserIdParams(*GetPasswordHashByUserIdParams) *sqlc.GetPasswordHashByUserIdParams
	ToUpdatePasswordHashParams(*UpdatePasswordHashParams) *sqlc.UpdatePasswordHashParams

	ToCreateOtpParams(*CreateOtpParams) *sqlc.CreateOtpParams
	ToGetOtpByEmailAndTypeParams(*GetOtpByEmailAndTypeParams) *sqlc.GetOtpByEmailAndTypeParams
	ToUpdateFailedAttemptsOtpByIdParams(*UpdateFailedAttemptsOtpByIdParams) *sqlc.UpdateFailedAttemptsOtpByIdParams
	ToDeleteOtpByEmailAndTypeParams(*DeleteOtpByEmailAndTypeParams) *sqlc.DeleteOtpByEmailAndTypeParams
	ToDeleteOtpByIdParams(*DeleteOtpByIdParams) *sqlc.DeleteOtpByIdParams

	ToCreateRefreshTokenParams(*CreateRefreshTokenParams) *sqlc.CreateRefreshTokenParams
	ToFindRefreshTokenByIdParams(*FindRefreshTokenByIdParams) *sqlc.FindRefreshTokenByIdParams
	ToDeleteRefreshTokenByIdParams(*DeleteRefreshTokenByIdParams) *sqlc.DeleteRefreshTokenByIdParams
	ToDeleteAllByAuthIdParams(*DeleteAllByAuthIdParams) *sqlc.DeleteAllByAuthIdParams

	ToGetAuthByProviderIdParams(*GetAuthByProviderIdParams) *sqlc.GetAuthByProviderIdParams
	ToCreateAuthForExistingUserParams(*CreateAuthForExistingUserParams) *sqlc.CreateAuthForExistingUserParams
	ToUpdateProviderRefreshTokenByIdParams(*UpdateProviderRefreshTokenByIdParams) *sqlc.UpdateProviderRefreshTokenByIdParams
	ToGetUserIdByEmailParams(*GetUserIdByEmailParams) *sqlc.GetUserIdByEmailParams

	ToCreateRefreshTokenResult(*sqlc.CreateRefreshTokenRow) *CreateRefreshTokenResult
	ToDeleteRefreshTokenByIdResult(*sqlc.DeleteRefreshTokenByIdRow) *DeleteRefreshTokenByIdResult
	ToFindRefreshTokenByIdResult(*sqlc.FindRefreshTokenByIdRow) *FindRefreshTokenByIdResult
	ToGetAuthByEmailResult(*sqlc.GetAuthByEmailRow) *GetAuthByEmailResult
	ToGetAuthByIdResult(*sqlc.GetAuthByIdRow) *GetAuthByIdResult
	ToGetOtpByEmailAndTypeResult(*sqlc.GetOtpByEmailAndTypeRow) *GetOtpByEmailAndTypeResult
	ToGetPasswordHashByUserIdResult(*sqlc.GetPasswordHashByUserIdRow) *GetPasswordHashByUserIdResult
	ToGetAuthByProviderIdResult(*sqlc.GetAuthByProviderIdRow) *GetAuthByProviderIdResult
	ToGetUserIdByEmailResult(*sqlc.GetUserIdByEmailRow) *GetUserIdByEmailResult
}
