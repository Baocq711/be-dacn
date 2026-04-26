package dto

type SendOtpEmailRequest struct {
	To         string `validate:"required,email" mod:"lcase,trim"`
	Otp        string `validate:"required,len=6" mod:"trim"`
	TTLSeconds int64  `validate:"required,min=1"`
}
