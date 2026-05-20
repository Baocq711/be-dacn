package enum

//go:generate go run github.com/dmarkham/enumer -type=Gender -sql -trimprefix=Gender -transform=lower -linecomment -typederrors -output=enum_impl.go
type Gender int

const (
	GenderMALE Gender = iota
	GenderFEMALE
	GenderOTHER
)
