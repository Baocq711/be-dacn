package enum

//go:generate go run github.com/dmarkham/enumer -type=PaymentMethod,PaymentStatus -sql -trimprefix=PaymentMethod_,PaymentStatus_ -transform=lower -linecomment -typederrors -output=enum_impl.go

type PaymentMethod int

const (
	PaymentMethod_UNSPECIFIED PaymentMethod = iota
	PaymentMethod_COD
	PaymentMethod_BANK_TRANSFER
	PaymentMethod_CREDIT_CARD
	PaymentMethod_E_WALLET
	PaymentMethod_VNPAY
)

type PaymentStatus int

const (
	PaymentStatus_UNSPECIFIED PaymentStatus = iota
	PaymentStatus_PENDING
	PaymentStatus_PAID
	PaymentStatus_FAILED
	PaymentStatus_REFUNDED
)
