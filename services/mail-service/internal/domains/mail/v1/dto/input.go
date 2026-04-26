package dto

type SendOtpEmailInput struct {
	To         string
	Otp        string
	TTLSeconds int64
}
