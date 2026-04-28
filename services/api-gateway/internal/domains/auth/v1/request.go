package v1

type SignInBody struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type SignInRequest struct {
	Body SignInBody
}

type SignUpBody struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
	Name     string `json:"name" validate:"required"`
	Otp      string `json:"otp" validate:"required"`
}

type SignUpRequest struct {
	Body SignUpBody
}

type SignOutCookie struct {
	RefreshTokenId string `validate:"required"`
}

type SignOutRequest struct {
	Cookie SignOutCookie
}

type RefreshTokenCookie struct {
	RefreshTokenId string `validate:"required"`
}

type RefreshTokenRequest struct {
	Cookie RefreshTokenCookie
}

type ChangePasswordBody struct {
	CurrentPassword string `json:"currentPassword" validate:"required"`
	NewPassword     string `json:"newPassword" validate:"required,min=8"`
	ConfirmPassword string `json:"confirmPassword" validate:"required,eqfield=NewPassword"`
}

type ChangePasswordRequest struct {
	Body ChangePasswordBody
}

type SendSignUpOtpBody struct {
	Email string `json:"email" validate:"required,email"`
}

type SendSignUpOtpRequest struct {
	Body SendSignUpOtpBody
}

type GetGoogleAuthUrlQuery struct {
	RedirectUri string `form:"redirect_uri" mod:"trim"`
}

type GetGoogleAuthUrlRequest struct {
	Query GetGoogleAuthUrlQuery
}

type GoogleCallbackQuery struct {
	Code  string `form:"code"`
	State string `form:"state"`
	Error string `form:"error"`
}

type GoogleCallbackRequest struct {
	Query GoogleCallbackQuery
}
