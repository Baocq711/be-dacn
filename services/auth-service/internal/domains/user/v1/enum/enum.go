package enum

//go:generate go run github.com/dmarkham/enumer -type=Gender -sql -trimprefix=Gender -transform=upper -linecomment -typederrors -output=enum_impl.go

type Gender int

const (
	GenderUnknown Gender = iota
	GenderMale
	GenderFemale
	GenderOther
	GenderNotSpecified
)
