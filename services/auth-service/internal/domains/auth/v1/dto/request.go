package dto

type SignInRequest struct {
	Email    string `validate:"required,email" mod:"lcase,trim"`
	Password string `validate:"required,min=8" mod:"trim"`
}

type SignUpRequest struct {
	Email    string `validate:"required,email" mod:"lcase,trim"`
	Password string `validate:"required,password_strong" mod:"trim"`
	Name     string `validate:"required" mod:"trim"`
	Otp      string `validate:"required,len=6" mod:"trim"`
}

type SendSignUpOtpRequest struct {
	Email string `validate:"required,email" mod:"lcase,trim"`
}

type SignOutRequest struct {
	RefreshTokenId string `validate:"required,uuidv7" mod:"trim"`
}

type RefreshTokenRequest struct {
	RefreshTokenId string `validate:"required,uuidv7" mod:"trim"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `validate:"required" mod:"trim"`
	ConfirmPassword string `validate:"required,eqfield=NewPassword" mod:"trim"`
	NewPassword     string `validate:"required,password_strong" mod:"trim"`
}

type GetGoogleAuthUrlRequest struct {
	RedirectUri string `mod:"trim"`
}

type GoogleCallbackRequest struct {
	Code  string `validate:"required" mod:"trim"`
	State string `validate:"required" mod:"trim"`
}
