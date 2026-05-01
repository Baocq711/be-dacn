package vnpay

// Vnpay response codes
const (
	ResponseCodeSuccess       = "00"
	ResponseCodeSuspected     = "07"
	ResponseCodeNotRegistered = "09"
	ResponseCodeInvalidAmount = "04"
	ResponseCodeInvalidHash   = "97"
	ResponseCodeOther         = "99"
)

// Ipn response codes
const (
	IpnSuccess        = "00"
	IpnOrderNotFound  = "01"
	IpnAlreadyUpdated = "02"
	IpnInvalidAmount  = "04"
	IpnInvalidHash    = "97"
	IpnUnknownError   = "99"
)
