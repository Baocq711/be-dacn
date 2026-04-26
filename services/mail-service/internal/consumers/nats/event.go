package nats

const (
	StreamName = "MAIL"

	OtpSignUpSubject         = "mail.otp.signup"
	OtpChangePasswordSubject = "mail.otp.change_password"
	OtpResetPasswordSubject  = "mail.otp.reset_password"
)

type OtpEvent struct {
	To         string `json:"to"`
	Otp        string `json:"otp"`
	TTLSeconds int64  `json:"ttlSeconds"`
}
