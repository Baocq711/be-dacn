package dto

import "github.com/google/uuid"

type SignInInput struct {
	Email    string
	Password string
}

type SignUpInput struct {
	Email    string
	Password string
	Name     string
	Otp      string
}

type SendSignUpOtpInput struct {
	Email string
}

type SendForgotPasswordOtpInput struct {
	Email string
}

type ResetPasswordInput struct {
	Email       string
	Otp         string
	NewPassword string
}

type SignOutInput struct {
	RefreshTokenId uuid.UUID
}

type RefreshTokenInput struct {
	RefreshTokenId uuid.UUID
}

type ChangePasswordInput struct {
	CurrentPassword string
	NewPassword     string
}

type GetGoogleAuthUrlInput struct {
	RedirectUri string
}

type GoogleCallbackInput struct {
	Code  string
	State string
}
