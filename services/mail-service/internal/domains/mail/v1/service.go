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
	SendOtpEmail(context.Context, *dto.SendOtpEmailInput) error
}

type service struct {
	mailer *mailer.Mailer
	logger *logger.Logger
}

func NewService(deps ServiceDeps) Service {
	return &service{
		mailer: deps.Mailer,
		logger: deps.Logger,
	}
}

func (s *service) SendOtpEmail(ctx context.Context, input *dto.SendOtpEmailInput) error {
	expiresInMinutes := (input.TTLSeconds + 59) / 60

	err := s.mailer.SendWithTemplate(input.To, "Mã xác thực OTP", "otp", &dto.OtpTemplateParams{
		Otp:              input.Otp,
		ExpiresInMinutes: expiresInMinutes,
	})
	if err != nil {
		s.logger.Error("Lỗi khi gửi email OTP", logger.Attr("to", input.To), logger.Attr("error", err))
		return fmt.Errorf("%w: %w", ErrSendOtpEmailFailed, err)
	}

	return nil
}
