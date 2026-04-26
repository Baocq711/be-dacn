package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	refreshTokenPrefix = "refresh_token:"
)

// RefreshTokenData holds the cached metadata for a refresh token.
type RefreshTokenData struct {
	AuthId uuid.UUID `json:"auth_id"`
	UserId uuid.UUID `json:"user_id"`
	RoleId uuid.UUID `json:"role_id"`
}

type RefreshTokenCache struct {
	client *redis.Client
}

func NewRefreshTokenCache(client *redis.Client) *RefreshTokenCache {
	return &RefreshTokenCache{client: client}
}

// Set caches a refresh token with its associated auth data.
func (c *RefreshTokenCache) Set(ctx context.Context, tokenId uuid.UUID, data *RefreshTokenData, ttl time.Duration) error {
	b, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal refresh token cache data: %w", err)
	}
	return c.client.Set(ctx, refreshTokenPrefix+tokenId.String(), b, ttl).Err()
}

// Get retrieves cached refresh token data. Returns nil if not found.
func (c *RefreshTokenCache) Get(ctx context.Context, tokenId uuid.UUID) (*RefreshTokenData, error) {
	b, err := c.client.Get(ctx, refreshTokenPrefix+tokenId.String()).Bytes()
	if err != nil {
		return nil, err
	}
	var data RefreshTokenData
	if err := json.Unmarshal(b, &data); err != nil {
		return nil, fmt.Errorf("unmarshal refresh token cache data: %w", err)
	}
	return &data, nil
}

// Delete removes a cached refresh token.
func (c *RefreshTokenCache) Delete(ctx context.Context, tokenId uuid.UUID) error {
	return c.client.Del(ctx, refreshTokenPrefix+tokenId.String()).Err()
}
