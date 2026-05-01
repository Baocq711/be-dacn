package main

import (
	"time"

	"github.com/Baocq711/be-dacn/mail-service/config"
	"github.com/Baocq711/be-dacn/mail-service/internal/clients/mailer"
	appnats "github.com/Baocq711/be-dacn/mail-service/internal/consumers/nats"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
)

func newLogger(env *config.Env) (*logger.Logger, error) {
	return logger.New(logger.Config{
		ServiceName: serviceName,
		Env:         logger.EnvDevelopment,
		Level:       levelLogger,
		Console: logger.ConsoleConfig{
			Enabled:     env.LoggerToConsole,
			Pretty:      true,
			EnableColor: env.LoggerColor,
		},
		File: logger.FileConfig{
			Enabled:          env.LoggerToFile,
			Dir:              "./logs",
			MaxSizeMB:        100,
			MaxAgeDays:       7,
			SplitByLevel:     true,
			CompressOldFiles: false,
		},
	})
}

func newMailer(env *config.Env) (*mailer.Mailer, error) {
	return mailer.New(mailer.Config{
		Host:     env.SmtpHost,
		Port:     env.SmtpPort,
		Username: env.SmtpUsername,
		Password: env.SmtpPassword,
		From:     env.SmtpFrom,
	})
}

func newLazyNATSClient(env *config.Env, rootLog *logger.Logger) (*appnats.LazyClient, error) {
	return appnats.NewLazyClient(appnats.Config{
		Url:           env.NatsUrl,
		Name:          env.NatsName,
		Username:      env.NatsUsername,
		Password:      env.NatsPassword,
		Timeout:       30 * time.Second,
		ReconnectWait: 10 * time.Second,
		MaxReconnects: -1,
		Logger:        rootLog.WithComponent("Nats"),
	})
}
