package dto

import appnats "github.com/Baocq711/be-dacn/mail-service/internal/consumers/nats"

//go:generate go run github.com/jmattheis/goverter/cmd/goverter gen ./

// goverter:converter
// goverter:output:file ./mapper_impl.go
// goverter:ignoreUnexported
// goverter:enum:unknown @ignore
type SubscriberMapper interface {
	ToSendOtpEmailRequest(*appnats.OtpEvent) *SendOtpEmailRequest
	ToSendOtpEmailInput(*SendOtpEmailRequest) *SendOtpEmailInput
}
