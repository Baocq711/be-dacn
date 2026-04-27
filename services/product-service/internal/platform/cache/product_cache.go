package cache

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	sharedRedis "github.com/Baocq711/be-dacn/shared/pkg/redis"
	"github.com/redis/go-redis/v9"
)

const (
	productByIdPrefix   = "product:id:"
	productBySlugPrefix = "product:slug:"
	productListPrefix   = "product:list:"

	ProductDetailTTL = 10 * time.Minute
	ProductListTTL   = 5 * time.Minute
)

type ProductCache struct {
	client *redis.Client
}

func NewProductCache(client *redis.Client) *ProductCache {
	return &ProductCache{client: client}
}

func (c *ProductCache) GetProductById(ctx context.Context, id string) ([]byte, error) {
	return c.client.Get(ctx, productByIdPrefix+id).Bytes()
}

func (c *ProductCache) SetProductById(ctx context.Context, id string, data []byte) error {
	return c.client.Set(ctx, productByIdPrefix+id, data, ProductDetailTTL).Err()
}

func (c *ProductCache) GetProductBySlug(ctx context.Context, slug string) ([]byte, error) {
	return c.client.Get(ctx, productBySlugPrefix+slug).Bytes()
}

func (c *ProductCache) SetProductBySlug(ctx context.Context, slug string, data []byte) error {
	return c.client.Set(ctx, productBySlugPrefix+slug, data, ProductDetailTTL).Err()
}

func (c *ProductCache) GetProductList(ctx context.Context, key string) ([]byte, error) {
	return c.client.Get(ctx, productListPrefix+key).Bytes()
}

func (c *ProductCache) SetProductList(ctx context.Context, key string, data []byte) error {
	return c.client.Set(ctx, productListPrefix+key, data, ProductListTTL).Err()
}

// InvalidateProduct removes caches for a specific product and all list caches.
func (c *ProductCache) InvalidateProduct(ctx context.Context, id string, slug string) error {
	keys := []string{productByIdPrefix + id}
	if slug != "" {
		keys = append(keys, productBySlugPrefix+slug)
	}
	if err := c.client.Del(ctx, keys...).Err(); err != nil {
		return err
	}
	return c.InvalidateAllLists(ctx)
}

// InvalidateAllLists removes all product list caches.
func (c *ProductCache) InvalidateAllLists(ctx context.Context) error {
	return sharedRedis.InvalidateByPattern(ctx, c.client, productListPrefix+"*")
}

// BuildListCacheKey creates a deterministic cache key from query parameters.
func BuildListCacheKey(params any) string {
	b, _ := json.Marshal(params)
	h := sha256.Sum256(b)
	return fmt.Sprintf("%x", h[:8])
}
