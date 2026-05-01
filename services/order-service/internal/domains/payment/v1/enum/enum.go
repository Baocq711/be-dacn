package enum

//go:generate go run github.com/dmarkham/enumer -type=PaymentMethod,PaymentStatus -sql -trimprefix=PaymentMethod,PaymentStatus -transform=upper -linecomment -typederrors -output=enum_impl.go

type PaymentMethod int

const (
	PaymentMethodUNSPECIFIED PaymentMethod = iota
	PaymentMethodCOD
	PaymentMethodBANK_TRANSFER
	PaymentMethodCREDIT_CARD
	PaymentMethodE_WALLET
	PaymentMethodVNPAY
)

type PaymentStatus int

const (
	PaymentStatusUNSPECIFIED PaymentStatus = iota
	PaymentStatusPENDING
	PaymentStatusPAID
	PaymentStatusFAILED
	PaymentStatusREFUNDED
)
