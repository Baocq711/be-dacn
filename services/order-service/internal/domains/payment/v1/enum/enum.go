package enum

//go:generate go run github.com/dmarkham/enumer -type=PaymentMethod,PaymentStatus -sql -trimprefix=PaymentMethod,PaymentStatus -transform=lower -linecomment -typederrors -output=enum_impl.go

type PaymentMethod int

const (
	PaymentMethodCOD PaymentMethod = iota
	PaymentMethodBANK_TRANSFER
	PaymentMethodCREDIT_CARD
	PaymentMethodE_WALLET
	PaymentMethodVNPAY
)

type PaymentStatus int

const (
	PaymentStatusPENDING PaymentStatus = iota
	PaymentStatusPAID
	PaymentStatusFAILED
	PaymentStatusREFUNDED
)
