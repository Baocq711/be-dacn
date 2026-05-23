package config

import (
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/utils/durationx"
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

	AccessTokenExpire  time.Duration `env:"ACCESS_TOKEN_EXPIRE,required"`
	RefreshTokenExpire time.Duration `env:"REFRESH_TOKEN_EXPIRE,required"`
	OtpExpire          time.Duration `env:"OTP_EXPIRE,required"`
	TokenPrivateKey    string        `env:"PRIVATE_KEY,required"`

	NatsUrl      string `env:"NATS_URL,required"`
	NatsName     string `env:"NATS_NAME,required"`
	NatsUsername string `env:"NATS_USERNAME,required"`
	NatsPassword string `env:"NATS_PASSWORD,required"`

	RedisHost     string `env:"REDIS_HOST" envDefault:"localhost"`
	RedisPort     string `env:"REDIS_PORT" envDefault:"6379"`
	RedisPassword string `env:"REDIS_PASSWORD" envDefault:""`
	RedisDB       int    `env:"REDIS_DB" envDefault:"0"`

	GoogleOAuthClientId     string        `env:"GOOGLE_OAUTH_CLIENT_ID,required"`
	GoogleOAuthClientSecret string        `env:"GOOGLE_OAUTH_CLIENT_SECRET,required"`
	GoogleOAuthRedirectUrl  string        `env:"GOOGLE_OAUTH_REDIRECT_URL,required"`
	GoogleOAuthDefaultRole  string        `env:"GOOGLE_OAUTH_DEFAULT_ROLE_ID" envDefault:"019d90d3-68d4-7a48-bc79-e02b9ef22e12"`
	OAuthStateTTL           time.Duration `env:"OAUTH_STATE_TTL" envDefault:"10m"`

	CloudinaryCloudName string `env:"CLOUDINARY_CLOUD_NAME,required"`
	CloudinaryAPIKey    string `env:"CLOUDINARY_API_KEY,required"`
	CloudinaryAPISecret string `env:"CLOUDINARY_API_SECRET,required"`
}

func NewEnv() (*Env, error) {
	_ = godotenv.Load()

	cfg, err := env.ParseAsWithOptions[Env](env.Options{
		FuncMap: map[reflect.Type]env.ParserFunc{
			reflect.TypeFor[time.Duration](): func(v string) (any, error) {
				return durationx.Parse(v)
			},
		},
	})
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
	if cfg.AccessTokenExpire <= 0 {
		return fmt.Errorf("ACCESS_TOKEN_EXPIRE phải lớn hơn 0")
	}
	if cfg.RefreshTokenExpire <= 0 {
		return fmt.Errorf("REFRESH_TOKEN_EXPIRE phải lớn hơn 0")
	}
	if cfg.OtpExpire <= 0 {
		return fmt.Errorf("OTP_EXPIRE phải lớn hơn 0")
	}
	privateKeyBytes, err := hex.DecodeString(cfg.TokenPrivateKey)
	if err != nil {
		return fmt.Errorf("PRIVATE_KEY không hợp lệ: %v", err)
	}
	if len(privateKeyBytes) != ed25519.PrivateKeySize {
		return fmt.Errorf("PRIVATE_KEY không hợp lệ")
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
