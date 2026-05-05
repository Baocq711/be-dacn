package dto

type OtpTemplateParams struct {
	Otp              string `json:"otp"`
	ExpiresInMinutes int64  `json:"expiresInMinutes"`
}
