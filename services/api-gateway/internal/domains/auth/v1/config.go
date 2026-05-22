package v1

import "time"

type ClientTimeoutConfig struct {
	SignIn                time.Duration
	SignUp                time.Duration
	SendSignUpOtp         time.Duration
	SendForgotPasswordOtp time.Duration
	ResetPassword         time.Duration
	SignOut               time.Duration
	RefreshToken          time.Duration
	ChangePassword        time.Duration
	GetGoogleAuthUrl      time.Duration
	GoogleCallback        time.Duration
}

type ClientTimeWaitConfig struct {
	SignIn                time.Duration
	SignUp                time.Duration
	SendSignUpOtp         time.Duration
	SendForgotPasswordOtp time.Duration
	ResetPassword         time.Duration
	SignOut               time.Duration
	RefreshToken          time.Duration
	ChangePassword        time.Duration
	GetGoogleAuthUrl      time.Duration
	GoogleCallback        time.Duration
}
