package modules

import (
	"github.com/Baocq711/be-dacn/mail-service/internal/clients/mailer"
	mailV1 "github.com/Baocq711/be-dacn/mail-service/internal/domains/mail/v1"
	mailDto "github.com/Baocq711/be-dacn/mail-service/internal/domains/mail/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/nats-io/nats.go/jetstream"
)

type MailModuleDeps struct {
	JetStream  jetstream.JetStream
	Mailer     *mailer.Mailer
	Logger     *logger.Logger
	Validation *validation.Validation
}

func InitMailModule(deps MailModuleDeps) *mailV1.Subscriber {
	service := mailV1.NewService(mailV1.ServiceDeps{
		Mailer: deps.Mailer,
		Logger: deps.Logger.WithComponent("MailService"),
	})

	return mailV1.NewSubscriber(mailV1.SubscriberDeps{
		JetStream:  deps.JetStream,
		Service:    service,
		Validation: deps.Validation,
		Mapper:     &mailDto.SubscriberMapperImpl{},
		Logger:     deps.Logger.WithComponent("MailSubscriber"),
	})
}
