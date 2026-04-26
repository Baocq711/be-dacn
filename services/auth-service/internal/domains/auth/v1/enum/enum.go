package enum

//go:generate go run github.com/dmarkham/enumer -type=AuthProvider,OtpType -sql -trimprefix=AuthProvider,OtpType -transform=upper -linecomment -typederrors -output=enum_impl.go

type AuthProvider int

const (
	AuthProviderUNSPECIFIED AuthProvider = iota
	AuthProviderLOCAL
	AuthProviderGOOGLE
)

type OtpType int

const (
	OtpTypeUNSPECIFIED OtpType = iota
	OtpTypeSIGN_UP
	OtpTypeCHANGE_PASSWORD
	OtpTypeRESET_PASSWORD
)
