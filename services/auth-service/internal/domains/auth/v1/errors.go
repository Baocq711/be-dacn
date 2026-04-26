package v1

import "errors"

var (
	ErrAuthNotFound           = errors.New("auth not found")
	ErrAuthAlreadyExists      = errors.New("auth already exists")
	ErrOtpNotFound            = errors.New("otp not found")
	ErrRefreshTokenNotFound   = errors.New("refresh token not found")
	ErrUserNotFound           = errors.New("user not found")
	ErrInvalidOAuthState      = errors.New("invalid oauth state")
	ErrGoogleEmailNotVerified = errors.New("google email not verified")
	ErrGoogleExchangeFailed   = errors.New("google token exchange failed")
	ErrGoogleUserInfoFailed   = errors.New("fetch google userinfo failed")
)
