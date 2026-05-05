package mail

import (
	"github.com/Baocq711/be-dacn/mail-service/internal/domains/mail/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/nats-io/nats.go/jetstream"
)

type SubscriberDeps struct {
	JetStream  jetstream.JetStream
	Service    Service
	Validation *validation.Validation
	Mapper     dto.SubscriberMapper
	Logger     *logger.Logger
}

type Subscriber struct {
	jetStream  jetstream.JetStream
	service    Service
	validation *validation.Validation
	mapper     dto.SubscriberMapper
	logger     *logger.Logger
}

func NewSubscriber(deps SubscriberDeps) *Subscriber {
	return &Subscriber{
		jetStream:  deps.JetStream,
		service:    deps.Service,
		validation: deps.Validation,
		mapper:     deps.Mapper,
		logger:     deps.Logger,
	}
}

func (s *Subscriber) StartAll() error {
	if err := s.startOtpSignUpConsumer(); err != nil {
		return err
	}

	if err := s.startOtpChangePasswordConsumer(); err != nil {
		return err
	}

	if err := s.startOtpResetPasswordConsumer(); err != nil {
		return err
	}

	return nil
}
