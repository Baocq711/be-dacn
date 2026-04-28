package enum

//go:generate go run github.com/dmarkham/enumer -type=CartStatus -sql -trimprefix=CartStatus -transform=upper -linecomment -typederrors -output=enum_impl.go

type CartStatus int

const (
	CartStatusUnspecified CartStatus = iota
	CartStatusActive
	CartStatusCheckedOut
	CartStatusAbandoned
)
