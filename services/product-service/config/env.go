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

	DatabaseHost     string `env:"DATABASE_HOST,required"`
	DatabasePort     int    `env:"DATABASE_PORT,required"`
	DatabaseUser     string `env:"DATABASE_USER,required"`
	DatabasePassword string `env:"DATABASE_PASSWORD,required"`
	DatabaseName     string `env:"DATABASE_NAME,required"`
	DatabaseSSLMode  string `env:"DATABASE_SSLMODE,required"`
	TimeZone         string `env:"TIMEZONE,required"`

	CloudinaryCloudName string `env:"CLOUDINARY_CLOUD_NAME,required"`
	CloudinaryAPIKey    string `env:"CLOUDINARY_API_KEY,required"`
	CloudinaryAPISecret string `env:"CLOUDINARY_API_SECRET,required"`

	TryOnBaseUrl string `env:"TRYON_BASE_Url" envDefault:""`

	RedisHost     string `env:"REDIS_HOST" envDefault:"localhost"`
	RedisPort     string `env:"REDIS_PORT" envDefault:"6379"`
	RedisPassword string `env:"REDIS_PASSWORD" envDefault:""`
	RedisDB       int    `env:"REDIS_DB" envDefault:"0"`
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
	if cfg.DatabasePort <= 0 || cfg.DatabasePort > 65535 {
		return fmt.Errorf("DATABASE_PORT không hợp lệ: %d", cfg.DatabasePort)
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
