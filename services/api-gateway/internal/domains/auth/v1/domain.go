package v1

import "time"

type SignInInput struct {
	Email    string
	Password string
}

type SignInResult struct {
	AccessToken           string
	RefreshToken          string
	AccessTokenExpiresAt  time.Time
	RefreshTokenExpiresAt time.Time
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

type ForgotPasswordInput struct {
	Email string
}

type ResetPasswordInput struct {
	Email           string
	Otp             string
	NewPassword     string
	ConfirmPassword string
}

type SignOutInput struct {
	RefreshTokenId string
}

type RefreshTokenInput struct {
	RefreshTokenId string
}

type RefreshTokenResult struct {
	AccessToken           string
	RefreshToken          string
	AccessTokenExpiresAt  time.Time
	RefreshTokenExpiresAt time.Time
}

type ChangePasswordInput struct {
	CurrentPassword string
	ConfirmPassword string
	NewPassword     string
}

type GetGoogleAuthUrlInput struct {
	RedirectUri string
}

type GetGoogleAuthUrlResult struct {
	AuthUrl string
	State   string
}

type GoogleCallbackInput struct {
	Code  string
	State string
}

type GoogleCallbackResult struct {
	AccessToken           string
	RefreshToken          string
	AccessTokenExpiresAt  time.Time
	RefreshTokenExpiresAt time.Time
	RedirectUri           string
}
