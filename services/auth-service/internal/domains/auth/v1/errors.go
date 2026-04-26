package v1

import "errors"

var (
	ErrAuthNotFound         = errors.New("auth not found")
	ErrAuthAlreadyExists    = errors.New("auth already exists")
	ErrOtpNotFound          = errors.New("otp not found")
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
)
