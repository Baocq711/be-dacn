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
	PublishOtpSignUpEvent(ctx context.Context, event OtpSignUpEvent) (*jetstream.PubAck, error)
	// PublishOtpChangePasswordEvent(ctx context.Context, event OtpSignUpEvent) (*jetstream.PubAck, error)
	// PublishOtpResetPasswordEvent(ctx context.Context, event OtpSignUpEvent) (*jetstream.PubAck, error)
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

func (p *publisher) PublishOtpSignUpEvent(ctx context.Context, event OtpSignUpEvent) (*jetstream.PubAck, error) {
	return p.publish(ctx, OTPSignUpSubject, event)
}

// func (p *publisher) PublishOtpChangePasswordEvent(ctx context.Context, event OtpSignUpEvent) (*jetstream.PubAck, error) {
// 	return p.publish(ctx, OtpChangePasswordSubject, event)
// }

// func (p *publisher) PublishOtpResetPasswordEvent(ctx context.Context, event OtpSignUpEvent) (*jetstream.PubAck, error) {
// 	return p.publish(ctx, OtpResetPasswordSubject, event)
// }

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
