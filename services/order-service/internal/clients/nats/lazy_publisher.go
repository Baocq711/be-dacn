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
	pub, err := NewPublisher(PublisherConfig{JetStream: client.JetStream()})
	if err != nil {
		_ = client.Close()
		return fmt.Errorf("lazy create publisher: %w", err)
	}
	lp.client = client
	lp.pub = pub
	return nil
}

func (lp *LazyPublisher) ensure() (Publisher, error) {
	lp.mu.Lock()
	defer lp.mu.Unlock()
	if err := lp.init(); err != nil {
		return nil, err
	}
	return lp.pub, nil
}

func (lp *LazyPublisher) PublishOrderCreated(ctx context.Context, event OrderCreatedEvent) (*jetstream.PubAck, error) {
	pub, err := lp.ensure()
	if err != nil {
		return nil, err
	}
	return pub.PublishOrderCreated(ctx, event)
}

func (lp *LazyPublisher) PublishOrderStatusChanged(ctx context.Context, event OrderStatusChangedEvent) (*jetstream.PubAck, error) {
	pub, err := lp.ensure()
	if err != nil {
		return nil, err
	}
	return pub.PublishOrderStatusChanged(ctx, event)
}

func (lp *LazyPublisher) PublishPaymentSucceeded(ctx context.Context, event PaymentEvent) (*jetstream.PubAck, error) {
	pub, err := lp.ensure()
	if err != nil {
		return nil, err
	}
	return pub.PublishPaymentSucceeded(ctx, event)
}

func (lp *LazyPublisher) PublishPaymentFailed(ctx context.Context, event PaymentEvent) (*jetstream.PubAck, error) {
	pub, err := lp.ensure()
	if err != nil {
		return nil, err
	}
	return pub.PublishPaymentFailed(ctx, event)
}

func (lp *LazyPublisher) Close() error {
	lp.mu.Lock()
	defer lp.mu.Unlock()
	if lp.client == nil {
		return nil
	}
	return lp.client.Close()
}
