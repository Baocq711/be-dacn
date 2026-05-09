package vnpay

import "fmt"

//go:generate go run github.com/dmarkham/enumer -type=ResponseCode,Ipn -sql -trimprefix=ResponseCode,Ipn -linecomment -typederrors -output=enum_impl.go

type ResponseCode int64

const (
	ResponseCodeSuccess       ResponseCode = 0
	ResponseCodeSuspected     ResponseCode = 7
	ResponseCodeNotRegistered ResponseCode = 9
	ResponseCodeInvalidAmount ResponseCode = 4
	ResponseCodeInvalidHash   ResponseCode = 97
	ResponseCodeOther         ResponseCode = 99
)

type Ipn int64

const (
	IpnSuccess        Ipn = 0
	IpnOrderNotFound  Ipn = 1
	IpnAlreadyUpdated Ipn = 2
	IpnInvalidAmount  Ipn = 4
	IpnInvalidHash    Ipn = 97
	IpnUnknownError   Ipn = 99
)

func (n ResponseCode) FormatNumber() string {
	return fmt.Sprintf("%02d", n)
}

func (n Ipn) FormatNumber() string {
	return fmt.Sprintf("%02d", n)
}
