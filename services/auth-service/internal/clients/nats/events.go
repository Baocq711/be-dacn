package nats

const (
	OTPSignUpSubject         = "mail.otp.signup"
	OTPChangePasswordSubject = "mail.otp.change_password"
	OTPResetPasswordSubject  = "mail.otp.reset_password"
)

type OtpEvent struct {
	To         string `json:"to"`
	Otp        string `json:"otp"`
	TTLSeconds int64  `json:"ttlSeconds"`
}

// Deprecated: dùng OtpEvent thay thế. Giữ lại alias để backward compatibility.
type OtpSignUpEvent = OtpEvent
