package nats

import (
	"context"
	"fmt"
	"sync"

	"github.com/nats-io/nats.go/jetstream"
)

type LazyClient struct {
	cfg Config

	mu     sync.Mutex
	client *Client
}

func NewLazyClient(cfg Config) (*LazyClient, error) {
	cfg = cfg.withDefaults()
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return &LazyClient{cfg: cfg}, nil
}

func (lc *LazyClient) Connect() error {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	if lc.client != nil {
		return nil
	}

	client, err := New(lc.cfg)
	if err != nil {
		return fmt.Errorf("lazy connect nats: %w", err)
	}

	lc.client = client
	return nil
}

func (lc *LazyClient) IsConnected() bool {
	lc.mu.Lock()
	defer lc.mu.Unlock()
	return lc.client != nil
}

func (lc *LazyClient) JetStream() jetstream.JetStream {
	lc.mu.Lock()
	defer lc.mu.Unlock()
	if lc.client == nil {
		return nil
	}
	return lc.client.JetStream()
}

func (lc *LazyClient) EnsureStream(ctx context.Context, name string, subjects []string) (jetstream.Stream, error) {
	lc.mu.Lock()
	client := lc.client
	lc.mu.Unlock()

	if client == nil {
		return nil, fmt.Errorf("nats client not connected")
	}

	return client.EnsureStream(ctx, name, subjects)
}

func (lc *LazyClient) Close() error {
	lc.mu.Lock()
	defer lc.mu.Unlock()

	if lc.client == nil {
		return nil
	}

	return lc.client.Close()
}
