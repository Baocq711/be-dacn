package dto

type SendOtpEmailInput struct {
	To         string `json:"to"`
	Otp        string `json:"otp"`
	TTLSeconds int64  `json:"ttlSeconds"`
}
