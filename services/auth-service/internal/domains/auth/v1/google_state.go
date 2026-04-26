package v1

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

const googleStatePrefix = "oauth:google:state:"

// GoogleStateData is the payload associated with an OAuth state token.
type GoogleStateData struct {
	RedirectURI string `json:"redirect_uri"`
}

// GoogleStateStore keeps short-lived state tokens to mitigate CSRF in the OAuth flow.
// Backed by Redis when available; otherwise falls back to an in-memory store.
type GoogleStateStore struct {
	client *redis.Client
	ttl    time.Duration

	mu  sync.Mutex
	mem map[string]memEntry
}

type memEntry struct {
	data      GoogleStateData
	expiresAt time.Time
}

func NewGoogleStateStore(client *redis.Client, ttl time.Duration) *GoogleStateStore {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	return &GoogleStateStore{
		client: client,
		ttl:    ttl,
		mem:    make(map[string]memEntry),
	}
}

// Generate creates a cryptographically random state token, stores it, and returns it.
func (s *GoogleStateStore) Generate(ctx context.Context, data GoogleStateData) (string, error) {
	state, err := newRandomState(32)
	if err != nil {
		return "", err
	}
	if err := s.set(ctx, state, data); err != nil {
		return "", err
	}
	return state, nil
}

// Consume validates the state token and removes it. Returns ErrInvalidOAuthState if missing/expired.
func (s *GoogleStateStore) Consume(ctx context.Context, state string) (*GoogleStateData, error) {
	if state == "" {
		return nil, ErrInvalidOAuthState
	}

	if s.client != nil {
		key := googleStatePrefix + state
		raw, err := s.client.GetDel(ctx, key).Bytes()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				return nil, ErrInvalidOAuthState
			}
			return nil, fmt.Errorf("redis getdel state: %w", err)
		}
		var data GoogleStateData
		if err := json.Unmarshal(raw, &data); err != nil {
			return nil, fmt.Errorf("unmarshal state: %w", err)
		}
		return &data, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.mem[state]
	if !ok {
		return nil, ErrInvalidOAuthState
	}
	delete(s.mem, state)
	if time.Now().After(entry.expiresAt) {
		return nil, ErrInvalidOAuthState
	}
	return &entry.data, nil
}

func (s *GoogleStateStore) set(ctx context.Context, state string, data GoogleStateData) error {
	if s.client != nil {
		raw, err := json.Marshal(data)
		if err != nil {
			return fmt.Errorf("marshal state: %w", err)
		}
		return s.client.Set(ctx, googleStatePrefix+state, raw, s.ttl).Err()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	// Opportunistically evict expired entries.
	now := time.Now()
	for k, v := range s.mem {
		if now.After(v.expiresAt) {
			delete(s.mem, k)
		}
	}
	s.mem[state] = memEntry{data: data, expiresAt: now.Add(s.ttl)}
	return nil
}

func newRandomState(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("read random: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
