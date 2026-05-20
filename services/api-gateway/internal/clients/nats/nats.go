package nats

import (
	"errors"
	"fmt"
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	defaultClientName    = "nats-client"
	defaultTimeout       = 5 * time.Second
	defaultReconnectWait = 2 * time.Second
	defaultMaxReconnects = 10
)

var (
	ErrNatsUrlRequired        = errors.New("nats url is required")
	ErrLoggerRequired         = errors.New("nats logger is required")
	ErrMixedAuthConfiguration = errors.New("nats token auth cannot be combined with username/password auth")
	ErrIncompleteUserInfo     = errors.New("nats username and password must be provided together")
)

type Config struct {
	Url           string
	Name          string
	Username      string
	Password      string
	Token         string
	Timeout       time.Duration
	ReconnectWait time.Duration
	MaxReconnects int
	Logger        *logger.Logger
}

type Client struct {
	conn *nats.Conn
	js   jetstream.JetStream
}

func New(cfg Config) (*Client, error) {
	cfg = cfg.withDefaults()
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	log := cfg.Logger.WithComponent(cfg.Name)
	conn, err := nats.Connect(cfg.Url, buildOptions(cfg, log)...)
	if err != nil {
		return nil, fmt.Errorf("connect nats: %w", err)
	}

	if err := conn.FlushTimeout(cfg.Timeout); err != nil {
		conn.Close()
		return nil, fmt.Errorf("flush nats connection: %w", err)
	}

	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("create jetstream context: %w", err)
	}

	return &Client{
		conn: conn,
		js:   js,
	}, nil
}

func (cfg Config) withDefaults() Config {
	if cfg.Name == "" {
		cfg.Name = defaultClientName
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultTimeout
	}
	if cfg.ReconnectWait <= 0 {
		cfg.ReconnectWait = defaultReconnectWait
	}
	if cfg.MaxReconnects == 0 {
		cfg.MaxReconnects = defaultMaxReconnects
	}

	return cfg
}

func (cfg Config) validate() error {
	var errs []error

	if cfg.Url == "" {
		errs = append(errs, ErrNatsUrlRequired)
	}
	if cfg.Logger == nil {
		errs = append(errs, ErrLoggerRequired)
	}
	if cfg.Token != "" && (cfg.Username != "" || cfg.Password != "") {
		errs = append(errs, ErrMixedAuthConfiguration)
	}
	if (cfg.Username == "") != (cfg.Password == "") {
		errs = append(errs, ErrIncompleteUserInfo)
	}

	return errors.Join(errs...)
}

func buildOptions(cfg Config, log *logger.Logger) []nats.Option {
	opts := []nats.Option{
		nats.Name(cfg.Name),
		nats.Timeout(cfg.Timeout),
		nats.ReconnectWait(cfg.ReconnectWait),
		nats.MaxReconnects(cfg.MaxReconnects),
		nats.DisconnectErrHandler(func(conn *nats.Conn, err error) {
			log.Warn("nats disconnected", logger.Attr("url", conn.ConnectedUrl()), logger.Attr("error", err))
		}),
		nats.ReconnectHandler(func(conn *nats.Conn) {
			log.Info("nats reconnected", logger.Attr("url", conn.ConnectedUrl()))
		}),
		nats.ClosedHandler(func(conn *nats.Conn) {
			log.Warn("nats closed", logger.Attr("error", conn.LastError()))
		}),
		nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) {
			log.Error("nats async error", logger.Attr("error", err))
		}),
	}

	if cfg.Token != "" {
		return append(opts, nats.Token(cfg.Token))
	}

	if cfg.Username != "" && cfg.Password != "" {
		return append(opts, nats.UserInfo(cfg.Username, cfg.Password))
	}

	return opts
}

func (c *Client) Conn() *nats.Conn {
	return c.conn
}

func (c *Client) JetStream() jetstream.JetStream {
	return c.js
}

func (c *Client) Close() error {
	if c == nil || c.conn == nil || c.conn.IsClosed() {
		return nil
	}

	if err := c.conn.Drain(); err != nil {
		c.conn.Close()
		return fmt.Errorf("drain nats connection: %w", err)
	}

	return nil
}
