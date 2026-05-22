package dto

type SignInRequest struct {
	Email    string `field:"email" validate:"required,email" mod:"lcase,trim"`
	Password string `field:"password" validate:"required,min=8" mod:"trim"`
}

type SignUpRequest struct {
	Email    string `field:"email" validate:"required,email" mod:"lcase,trim"`
	Password string `field:"password" validate:"required,password_strong" mod:"trim"`
	Name     string `field:"name" validate:"required" mod:"trim"`
	Otp      string `field:"otp" validate:"required,len=6" mod:"trim"`
}

type SendSignUpOtpRequest struct {
	Email string `field:"email" validate:"required,email" mod:"lcase,trim"`
}

type SendForgotPasswordOtpRequest struct {
	Email string `field:"email" validate:"required,email" mod:"lcase,trim"`
}

type ResetPasswordRequest struct {
	Email           string `field:"email" validate:"required,email" mod:"lcase,trim"`
	Otp             string `field:"otp" validate:"required,len=6" mod:"trim"`
	ConfirmPassword string `field:"confirmPassword" validate:"required,eqfield=NewPassword" mod:"trim"`
	NewPassword     string `field:"newPassword" validate:"required,password_strong" mod:"trim"`
}

type SignOutRequest struct {
	RefreshTokenId string `field:"refreshTokenId" validate:"required,uuidv7" mod:"trim"`
}

type RefreshTokenRequest struct {
	RefreshTokenId string `field:"refreshTokenId" validate:"required,uuidv7" mod:"trim"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `field:"currentPassword" validate:"required" mod:"trim"`
	ConfirmPassword string `field:"confirmPassword" validate:"required,eqfield=NewPassword" mod:"trim"`
	NewPassword     string `field:"newPassword" validate:"required,password_strong" mod:"trim"`
}

type GetGoogleAuthUrlRequest struct {
	RedirectUri string `field:"redirectUri" mod:"trim"`
}

type GoogleCallbackRequest struct {
	Code  string `field:"code" validate:"required" mod:"trim"`
	State string `field:"state" validate:"required" mod:"trim"`
}
