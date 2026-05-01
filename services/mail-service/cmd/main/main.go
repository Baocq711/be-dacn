package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Baocq711/be-dacn/mail-service/config"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
)

const (
	serviceName = "MailService"
	levelLogger = "debug"
)

func main() {
	env, err := config.NewEnv()
	if err != nil {
		slog.Error("Lỗi khi tải biến môi trường", logger.Attr("error", err))
		return
	}

	rootLog, err := newLogger(env)
	if err != nil {
		slog.Error("Lỗi khi khởi tạo logger", slog.String("error", err.Error()))
		return
	}
	defer rootLog.Close()

	log := rootLog.WithComponent("Main")
	log.Info("Starting Mail Service...")

	m, err := newMailer(env)
	if err != nil {
		log.Error("Lỗi khi khởi tạo mailer", logger.Attr("error", err))
		return
	}

	natsClient, err := newLazyNATSClient(env, rootLog)
	if err != nil {
		log.Error("Lỗi khi khởi tạo NATS client", logger.Attr("error", err))
		return
	}
	defer natsClient.Close()

	v := validation.New()
	validation.RegisterFieldTagName(v.Validator)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	startNATSInBackground(ctx, natsStartupDeps{
		Client:     natsClient,
		Mailer:     m,
		Logger:     rootLog,
		Validation: v,
	})

	log.Info("Mail service is running. Waiting for messages...")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Mail service shutting down...")
}
