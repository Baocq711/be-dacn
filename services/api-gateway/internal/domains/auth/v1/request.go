package v1

type SignInRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type SignUpRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
	Name     string `json:"name" validate:"required"`
	Otp      string `json:"otp" validate:"required"`
}

type SignOutRequest struct {
	RefreshTokenId string `validate:"required"`
}

type RefreshTokenRequest struct {
	RefreshTokenId string `validate:"required"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" validate:"required"`
	NewPassword     string `json:"newPassword" validate:"required,min=8"`
	ConfirmPassword string `json:"confirmPassword" validate:"required,eqfield=NewPassword"`
}

type SendSignUpOtpRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type GetGoogleAuthUrlRequest struct {
	RedirectUri string `form:"redirect_uri" mod:"trim"`
}

type GoogleCallbackRequest struct {
	Code  string `form:"code"`
	State string `form:"state"`
	Error string `form:"error"`
}
