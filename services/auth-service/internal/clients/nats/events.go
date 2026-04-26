package nats

const (
	OTPSignUpSubject         = "mail.otp.signup"
	OTPChangePasswordSubject = "mail.otp.change_password"
	OTPResetPasswordSubject  = "mail.otp.reset_password"
)

type OtpSignUpEvent struct {
	To         string `json:"to"`
	Otp        string `json:"otp"`
	TTLSeconds int64  `json:"ttlSeconds"`
}
