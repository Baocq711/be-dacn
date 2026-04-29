package dto

type SendOtpEmailRequest struct {
	To         string `field:"to" validate:"required,email" mod:"lcase,trim"`
	Otp        string `field:"otp" validate:"required,len=6" mod:"trim"`
	TTLSeconds int64  `field:"ttlSeconds" validate:"required,min=1"`
}
