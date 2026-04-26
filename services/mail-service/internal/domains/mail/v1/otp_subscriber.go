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
	consumer, err := s.js.CreateOrUpdateConsumer(context.Background(), appnats.StreamName, jetstream.ConsumerConfig{
		Durable:       "mail-otp-signup-consumer",
		FilterSubject: appnats.OtpSignUpSubject,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return fmt.Errorf("tạo OTP signup consumer: %w", err)
	}

	_, err = consumer.Consume(func(msg jetstream.Msg) {
		s.handleOtpEvent(msg)
	})
	if err != nil {
		return fmt.Errorf("khởi chạy OTP signup consumer: %w", err)
	}

	s.log.Info("OTP signup subscriber started", logger.Attr("subject", appnats.OtpSignUpSubject))
	return nil
}

func (s *Subscriber) handleOtpEvent(msg jetstream.Msg) {
	var event appnats.OtpEvent
	if err := json.Unmarshal(msg.Data(), &event); err != nil {
		s.log.Error("Lỗi khi unmarshal OTP event", logger.Attr("error", err))
		_ = msg.Term()
		return
	}

	req := s.mapper.ToSendOtpEmailRequest(&event)

	if err := s.validation.Parse(context.Background(), req); err != nil {
		s.log.Error("Lỗi khi validate OTP event", logger.Attr("error", err))
		_ = msg.Term()
		return
	}

	input := s.mapper.ToSendOtpEmailInput(req)

	if err := s.service.SendOtpEmail(context.Background(), input); err != nil {
		s.log.Error("Lỗi khi gửi email OTP", logger.Attr("to", input.To), logger.Attr("error", err))
		_ = msg.Nak()
		return
	}

	s.log.Info("OTP email sent", logger.Attr("to", input.To))
	_ = msg.Ack()
}
