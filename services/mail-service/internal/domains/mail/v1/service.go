package mail

import (
	"context"
	"fmt"

	"github.com/Baocq711/be-dacn/mail-service/internal/clients/mailer"
	"github.com/Baocq711/be-dacn/mail-service/internal/domains/mail/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
)

type ServiceDeps struct {
	Mailer *mailer.Mailer
	Logger *logger.Logger
}

type Service interface {
	SendOtpEmail(ctx context.Context, input *dto.SendOtpEmailInput) error
}

type service struct {
	mailer *mailer.Mailer
	log    *logger.Logger
}

func NewService(deps ServiceDeps) Service {
	return &service{
		mailer: deps.Mailer,
		log:    deps.Logger,
	}
}

func (s *service) SendOtpEmail(ctx context.Context, input *dto.SendOtpEmailInput) error {
	params := &dto.OtpTemplateParams{
		Otp:              input.Otp,
		ExpiresInMinutes: input.TTLSeconds / 60,
	}

	err := s.mailer.SendWithTemplate(input.To, "Mã xác thực OTP", "otp", params)
	if err != nil {
		s.log.Error("Lỗi khi gửi email OTP", logger.Attr("to", input.To), logger.Attr("error", err))
		return fmt.Errorf("gửi email OTP: %w", err)
	}

	return nil
}
