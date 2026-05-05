package dto

type SendOtpEmailRequest struct {
	To         string `json:"to" field:"to" validate:"required,email" mod:"lcase,trim"`
	Otp        string `json:"otp" field:"otp" validate:"required,len=6" mod:"trim"`
	TTLSeconds int64  `json:"ttlSeconds" field:"ttlSeconds" validate:"required,min=1"`
}
