package enum

//go:generate go run github.com/dmarkham/enumer -type=CartStatus -sql -trimprefix=CartStatus -transform=lower -linecomment -typederrors -output=enum_impl.go

type CartStatus int

const (
	CartStatusUNSPECIFIED CartStatus = iota
	CartStatusACTIVE
	CartStatusCHECKED_OUT
	CartStatusABANDONED
)
