package mail

import (
	"context"
	"encoding/json"
	"fmt"

	appnats "github.com/Baocq711/be-dacn/mail-service/internal/consumers/nats"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/nats-io/nats.go/jetstream"
)

func (s *Subscriber) startOtpSignUpConsumer() error {
	consumer, err := s.jetStream.CreateOrUpdateConsumer(context.Background(), appnats.StreamName, jetstream.ConsumerConfig{
		Durable:       "mail-otp-signup-consumer",
		FilterSubject: appnats.OtpSignUpSubject,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return fmt.Errorf("tạo OTP signup consumer: %w", err)
	}

	_, err = consumer.Consume(func(msg jetstream.Msg) {
		s.handleOtpEvent(msg, appnats.OtpSignUpSubject)
	})
	if err != nil {
		return fmt.Errorf("khởi chạy OTP signup consumer: %w", err)
	}

	s.logger.Info("OTP signup subscriber started", logger.Attr("subject", appnats.OtpSignUpSubject))
	return nil
}

func (s *Subscriber) startOtpChangePasswordConsumer() error {
	consumer, err := s.jetStream.CreateOrUpdateConsumer(context.Background(), appnats.StreamName, jetstream.ConsumerConfig{
		Durable:       "mail-otp-change-password-consumer",
		FilterSubject: appnats.OtpChangePasswordSubject,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return fmt.Errorf("tạo OTP change password consumer: %w", err)
	}

	_, err = consumer.Consume(func(msg jetstream.Msg) {
		s.handleOtpEvent(msg, appnats.OtpChangePasswordSubject)
	})
	if err != nil {
		return fmt.Errorf("khởi chạy OTP change password consumer: %w", err)
	}

	s.logger.Info("OTP change password subscriber started", logger.Attr("subject", appnats.OtpChangePasswordSubject))
	return nil
}

func (s *Subscriber) startOtpResetPasswordConsumer() error {
	consumer, err := s.jetStream.CreateOrUpdateConsumer(context.Background(), appnats.StreamName, jetstream.ConsumerConfig{
		Durable:       "mail-otp-reset-password-consumer",
		FilterSubject: appnats.OtpResetPasswordSubject,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return fmt.Errorf("tạo OTP reset password consumer: %w", err)
	}

	_, err = consumer.Consume(func(msg jetstream.Msg) {
		s.handleOtpEvent(msg, appnats.OtpResetPasswordSubject)
	})
	if err != nil {
		return fmt.Errorf("khởi chạy OTP reset password consumer: %w", err)
	}

	s.logger.Info("OTP reset password subscriber started", logger.Attr("subject", appnats.OtpResetPasswordSubject))
	return nil
}

func (s *Subscriber) handleOtpEvent(msg jetstream.Msg, subject string) {
	ctx := context.Background()

	var event appnats.OtpEvent
	if err := json.Unmarshal(msg.Data(), &event); err != nil {
		s.logger.Error("Lỗi khi unmarshal OTP event", logger.Attr("subject", subject), logger.Attr("error", err))
		_ = msg.Term()
		return
	}

	request := s.mapper.ToSendOtpEmailRequest(&event)
	if err := s.validation.Parse(ctx, request); err != nil {
		s.logger.Error("Lỗi khi validate OTP event", logger.Attr("subject", subject), logger.Attr("error", err))
		_ = msg.Term()
		return
	}

	input := s.mapper.ToSendOtpEmailInput(request)
	if err := s.service.SendOtpEmail(ctx, input); err != nil {
		s.logger.Error("Lỗi khi gửi email OTP", logger.Attr("subject", subject), logger.Attr("to", input.To), logger.Attr("error", err))
		_ = msg.Nak()
		return
	}

	s.logger.Info("OTP email sent", logger.Attr("subject", subject), logger.Attr("to", input.To))
	_ = msg.Ack()
}
