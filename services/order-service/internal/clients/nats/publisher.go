package nats

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/nats-io/nats.go/jetstream"
)

var ErrJetStreamRequired = errors.New("jetstream is required")

type Publisher interface {
	PublishOrderCreated(ctx context.Context, event OrderCreatedEvent) (*jetstream.PubAck, error)
	PublishOrderStatusChanged(ctx context.Context, event OrderStatusChangedEvent) (*jetstream.PubAck, error)
	PublishPaymentSucceeded(ctx context.Context, event PaymentEvent) (*jetstream.PubAck, error)
	PublishPaymentFailed(ctx context.Context, event PaymentEvent) (*jetstream.PubAck, error)
}

type publisher struct {
	js jetstream.JetStream
}

type PublisherConfig struct {
	JetStream jetstream.JetStream
}

func NewPublisher(cfg PublisherConfig) (Publisher, error) {
	if cfg.JetStream == nil {
		return nil, ErrJetStreamRequired
	}
	return &publisher{js: cfg.JetStream}, nil
}

func (p *publisher) PublishOrderCreated(ctx context.Context, event OrderCreatedEvent) (*jetstream.PubAck, error) {
	return p.publish(ctx, OrderEventCreated, event)
}

func (p *publisher) PublishOrderStatusChanged(ctx context.Context, event OrderStatusChangedEvent) (*jetstream.PubAck, error) {
	return p.publish(ctx, OrderEventStatusChanged, event)
}

func (p *publisher) PublishPaymentSucceeded(ctx context.Context, event PaymentEvent) (*jetstream.PubAck, error) {
	return p.publish(ctx, PaymentEventSucceeded, event)
}

func (p *publisher) PublishPaymentFailed(ctx context.Context, event PaymentEvent) (*jetstream.PubAck, error) {
	return p.publish(ctx, PaymentEventFailed, event)
}

func (p *publisher) publish(ctx context.Context, subject string, payload any) (*jetstream.PubAck, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal payload for subject %s: %w", subject, err)
	}
	ack, err := p.js.Publish(ctx, subject, data)
	if err != nil {
		return nil, fmt.Errorf("publish message to subject %s: %w", subject, err)
	}
	return ack, nil
}
