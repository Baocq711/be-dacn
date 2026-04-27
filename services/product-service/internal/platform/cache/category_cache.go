package cache

import (
	"context"
	"time"

	sharedRedis "github.com/Baocq711/be-dacn/shared/pkg/redis"
	"github.com/redis/go-redis/v9"
)

const (
	categoryByIdPrefix   = "category:id:"
	categoryBySlugPrefix = "category:slug:"
	categoryListPrefix   = "category:list:"

	CategoryDetailTTL = 30 * time.Minute
	CategoryListTTL   = 30 * time.Minute
)

type CategoryCache struct {
	client *redis.Client
}

func NewCategoryCache(client *redis.Client) *CategoryCache {
	return &CategoryCache{client: client}
}

func (c *CategoryCache) GetCategoryById(ctx context.Context, id string) ([]byte, error) {
	return c.client.Get(ctx, categoryByIdPrefix+id).Bytes()
}

func (c *CategoryCache) SetCategoryById(ctx context.Context, id string, data []byte) error {
	return c.client.Set(ctx, categoryByIdPrefix+id, data, CategoryDetailTTL).Err()
}

func (c *CategoryCache) GetCategoryBySlug(ctx context.Context, slug string) ([]byte, error) {
	return c.client.Get(ctx, categoryBySlugPrefix+slug).Bytes()
}

func (c *CategoryCache) SetCategoryBySlug(ctx context.Context, slug string, data []byte) error {
	return c.client.Set(ctx, categoryBySlugPrefix+slug, data, CategoryDetailTTL).Err()
}

func (c *CategoryCache) GetCategoryList(ctx context.Context, key string) ([]byte, error) {
	return c.client.Get(ctx, categoryListPrefix+key).Bytes()
}

func (c *CategoryCache) SetCategoryList(ctx context.Context, key string, data []byte) error {
	return c.client.Set(ctx, categoryListPrefix+key, data, CategoryListTTL).Err()
}

// InvalidateCategory removes caches for a specific category and all list caches.
func (c *CategoryCache) InvalidateCategory(ctx context.Context, id string, slug string) error {
	keys := []string{categoryByIdPrefix + id}
	if slug != "" {
		keys = append(keys, categoryBySlugPrefix+slug)
	}
	if err := c.client.Del(ctx, keys...).Err(); err != nil {
		return err
	}
	return c.InvalidateAllCaches(ctx)
}

// InvalidateAllCaches removes all category caches (lists + details).
func (c *CategoryCache) InvalidateAllCaches(ctx context.Context) error {
	if err := sharedRedis.InvalidateByPattern(ctx, c.client, categoryListPrefix+"*"); err != nil {
		return err
	}
	if err := sharedRedis.InvalidateByPattern(ctx, c.client, categoryByIdPrefix+"*"); err != nil {
		return err
	}
	return sharedRedis.InvalidateByPattern(ctx, c.client, categoryBySlugPrefix+"*")
}
