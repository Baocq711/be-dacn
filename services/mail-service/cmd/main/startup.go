package main

import (
	"context"
	"math"
	"time"

	"github.com/Baocq711/be-dacn/mail-service/cmd/main/modules"
	"github.com/Baocq711/be-dacn/mail-service/internal/clients/mailer"
	appnats "github.com/Baocq711/be-dacn/mail-service/internal/consumers/nats"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

type natsStartupDeps struct {
	Client     *appnats.LazyClient
	Mailer     *mailer.Mailer
	Logger     *logger.Logger
	Validation *validation.Validation
}

func startNATSInBackground(ctx context.Context, deps natsStartupDeps) {
	log := deps.Logger.WithComponent("NatsStartup")

	go func() {
		const (
			baseDelay = 2 * time.Second
			maxDelay  = 30 * time.Second
		)
		attempt := 0

		for {
			if ctx.Err() != nil {
				log.Info("NATS startup cancelled")
				return
			}

			if err := deps.Client.Connect(); err != nil {
				attempt++
				delay := time.Duration(math.Min(
					float64(baseDelay)*math.Pow(2, float64(attempt-1)),
					float64(maxDelay),
				))
				log.Warn("Không thể kết nối NATS, thử lại sau",
					logger.Attr("attempt", attempt),
					logger.Attr("delay", delay.String()),
					logger.Attr("error", err),
				)

				select {
				case <-ctx.Done():
					log.Info("NATS startup cancelled")
					return
				case <-time.After(delay):
					continue
				}
			}

			log.Info("Đã kết nối NATS thành công")

			if _, err := deps.Client.EnsureStream(ctx, appnats.StreamName, []string{"mail.>"}); err != nil {
				log.Error("Lỗi khi tạo NATS stream", logger.Attr("error", err))
				return
			}

			subscriber := modules.RegisterAllServices(modules.RegisterAllServicesDeps{
				JetStream:  deps.Client.JetStream(),
				Mailer:     deps.Mailer,
				Logger:     deps.Logger,
				Validation: deps.Validation,
			})

			if err := subscriber.StartAll(); err != nil {
				log.Error("Lỗi khi khởi chạy subscriber", logger.Attr("error", err))
				return
			}

			log.Info("NATS subscribers đã khởi chạy thành công")
			return
		}
	}()
}
