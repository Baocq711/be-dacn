package modules

import (
	"github.com/Baocq711/be-dacn/mail-service/internal/clients/mailer"
	mailV1 "github.com/Baocq711/be-dacn/mail-service/internal/domains/mail/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/nats-io/nats.go/jetstream"
)

type RegisterAllServicesDeps struct {
	JetStream  jetstream.JetStream
	Mailer     *mailer.Mailer
	Logger     *logger.Logger
	Validation *validation.Validation
}

func RegisterAllServices(deps RegisterAllServicesDeps) *mailV1.Subscriber {
	return InitMailModule(MailModuleDeps{
		JetStream:  deps.JetStream,
		Mailer:     deps.Mailer,
		Logger:     deps.Logger,
		Validation: deps.Validation,
	})
}
