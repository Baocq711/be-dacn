package vnpay

// VNPay response codes
const (
	ResponseCodeSuccess       = "00"
	ResponseCodeSuspected     = "07"
	ResponseCodeNotRegistered = "09"
	ResponseCodeInvalidAmount = "04"
	ResponseCodeInvalidHash   = "97"
	ResponseCodeOther         = "99"
)

// IPN response codes
const (
	IPNSuccess        = "00"
	IPNOrderNotFound  = "01"
	IPNAlreadyUpdated = "02"
	IPNInvalidAmount  = "04"
	IPNInvalidHash    = "97"
	IPNUnknownError   = "99"
)
