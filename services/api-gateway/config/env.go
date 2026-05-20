package config

import (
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

	CookieDomain   string `env:"COOKIE_DOMAIN" envDefault:"localhost"`
	CookieSecure   bool   `env:"COOKIE_SECURE" envDefault:"false"`
	CookieSameSite string `env:"COOKIE_SAME_SITE" envDefault:"lax"`

	// Địa chỉ gRPC Microservices
	AuthServiceAddr    string `env:"AUTH_SERVICE_ADDR,required"`
	ProductServiceAddr string `env:"PRODUCT_SERVICE_ADDR,required"`
	CartServiceAddr    string `env:"CART_SERVICE_ADDR,required"`
	OrderServiceAddr   string `env:"ORDER_SERVICE_ADDR,required"`
	AddressServiceAddr string `env:"ADDRESS_SERVICE_ADDR,required"`

	RequestTimeout time.Duration `env:"REQUEST_TIMEOUT" envDefault:"10m"`
	PublicKeyHex   string        `env:"PUBLIC_KEY_HEX,required"`
	TokenIssuer    string        `env:"TOKEN_ISSUER" envDefault:"auth-service"`

	// TryOnBaseUrl string `env:"TRYON_BASE_URL,required"`

	// Vnpay
	VnpayFrontendReturnUrl string `env:"VNPAY_FRONTEND_RETURN_URL,required"`

	// OAuth
	FrontendUrl string `env:"FRONTEND_URL,required"`

	// Redis
	RedisHost     string `env:"REDIS_HOST"`
	RedisPort     string `env:"REDIS_PORT"`
	RedisPassword string `env:"REDIS_PASSWORD"`
	RedisDB       int    `env:"REDIS_DB"`

	// NATS
	NatsUrl      string `env:"NATS_URL" envDefault:"nats://nats:4222"`
	NatsName     string `env:"NATS_NAME" envDefault:"api-gateway"`
	NatsUsername string `env:"NATS_USERNAME"`
	NatsPassword string `env:"NATS_PASSWORD"`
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
	if cfg.RequestTimeout <= 0 {
		return fmt.Errorf("REQUEST_TIMEOUT phải lớn hơn 0")
	}
	if cfg.PublicKeyHex == "" {
		return fmt.Errorf("PUBLIC_KEY_HEX không được rỗng")
	}
	return nil
}

func formatEnvError(err error) error {
	if aggErr, ok := errors.AsType[env.AggregateError](err); ok {
		var msgs []string
		for _, e := range aggErr.Errors {
			msgs = append(msgs, e.Error())
		}
		return fmt.Errorf("lỗi khi parse biến môi trường:\n  - %s", strings.Join(msgs, "\n  - "))
	}
	return fmt.Errorf("lỗi khi parse biến môi trường: %w", err)
}
