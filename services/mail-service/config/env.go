package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Env struct {
	ServerHost string `env:"SERVER_HOST,required"`
	ServerPort string `env:"SERVER_PORT,required"`

	LoggerColor     bool `env:"LOGGER_COLOR" envDefault:"true"`
	LoggerToFile    bool `env:"LOGGER_TO_FILE" envDefault:"true"`
	LoggerToConsole bool `env:"LOGGER_TO_CONSOLE" envDefault:"true"`

	SmtpHost     string `env:"SMTP_HOST,required"`
	SmtpPort     int    `env:"SMTP_PORT,required"`
	SmtpUsername string `env:"SMTP_USERNAME,required"`
	SmtpPassword string `env:"SMTP_PASSWORD,required"`
	SmtpFrom     string `env:"SMTP_FROM,required"`

	NatsUrl      string `env:"NATS_URL,required"`
	NatsName     string `env:"NATS_NAME" envDefault:"mail-service"`
	NatsUsername string `env:"NATS_USERNAME"`
	NatsPassword string `env:"NATS_PASSWORD"`
}

func NewEnv() (*Env, error) {
	_ = godotenv.Load()

	cfg, err := env.ParseAs[Env]()
	if err != nil {
		return nil, formatEnvError(err)
	}

	if err := validateEnv(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func validateEnv(cfg *Env) error {
	if cfg.SmtpPort <= 0 || cfg.SmtpPort > 65535 {
		return fmt.Errorf("SMTP_PORT không hợp lệ: %d", cfg.SmtpPort)
	}
	return nil
}

func formatEnvError(err error) error {
	if agg, ok := errors.AsType[env.AggregateError](err); ok {
		msgs := make([]string, 0, len(agg.Errors))
		for _, e := range agg.Errors {
			msgs = append(msgs, humanizeEnvError(e))
		}
		return fmt.Errorf("config không hợp lệ:\n - %s", strings.Join(msgs, "\n - "))
	}

	return fmt.Errorf("config không hợp lệ: %s", humanizeEnvError(err))
}

func humanizeEnvError(err error) string {
	if notSet, ok := errors.AsType[env.VarIsNotSetError](err); ok {
		return fmt.Sprintf("thiếu biến môi trường %q", notSet.Key)
	}

	if empty, ok := errors.AsType[env.EmptyVarError](err); ok {
		return fmt.Sprintf("biến môi trường %q không được rỗng", empty.Key)
	}

	if parseErr, ok := errors.AsType[env.ParseError](err); ok {
		return fmt.Sprintf(
			"field %q có giá trị không đúng kiểu %q: %v",
			parseErr.Name,
			parseErr.Type.String(),
			parseErr.Err,
		)
	}

	return err.Error()
}
