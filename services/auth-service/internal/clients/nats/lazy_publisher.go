package nats

import (
	"context"
	"fmt"
	"sync"

	"github.com/nats-io/nats.go/jetstream"
)

type LazyPublisher struct {
	cfg Config

	mu     sync.Mutex
	client *Client
	pub    Publisher
}

func NewLazyPublisher(cfg Config) (*LazyPublisher, error) {
	cfg = cfg.withDefaults()
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return &LazyPublisher{cfg: cfg}, nil
}

func (lp *LazyPublisher) init() error {
	if lp.pub != nil {
		return nil
	}

	client, err := New(lp.cfg)
	if err != nil {
		return fmt.Errorf("lazy connect nats: %w", err)
	}

	pub, err := NewPublisher(PublisherConfig{
		JetStream: client.JetStream(),
	})
	if err != nil {
		client.Close()
		return fmt.Errorf("lazy create publisher: %w", err)
	}

	lp.client = client
	lp.pub = pub
	return nil
}

func (lp *LazyPublisher) PublishOtpSignUpEvent(ctx context.Context, event OtpEvent) (*jetstream.PubAck, error) {
	lp.mu.Lock()
	err := lp.init()
	lp.mu.Unlock()
	if err != nil {
		return nil, err
	}

	return lp.pub.PublishOtpSignUpEvent(ctx, event)
}

func (lp *LazyPublisher) PublishOtpResetPasswordEvent(ctx context.Context, event OtpEvent) (*jetstream.PubAck, error) {
	lp.mu.Lock()
	err := lp.init()
	lp.mu.Unlock()
	if err != nil {
		return nil, err
	}

	return lp.pub.PublishOtpResetPasswordEvent(ctx, event)
}

func (lp *LazyPublisher) Close() error {
	lp.mu.Lock()
	defer lp.mu.Unlock()

	if lp.client == nil {
		return nil
	}

	return lp.client.Close()
}
