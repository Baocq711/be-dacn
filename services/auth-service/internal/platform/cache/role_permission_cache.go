package cache

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const rolePermissionPrefix = "auth:role_permissions:"

type RolePermissionCache struct {
	client *redis.Client
}

func NewRolePermissionCache(client *redis.Client) *RolePermissionCache {
	return &RolePermissionCache{client: client}
}

// InvalidateByRoleId deletes the cached permissions for a single role.
func (c *RolePermissionCache) InvalidateByRoleId(ctx context.Context, roleId uuid.UUID) error {
	return c.client.Del(ctx, rolePermissionPrefix+roleId.String()).Err()
}

// InvalidateByRoleIds deletes the cached permissions for multiple roles using a pipeline.
func (c *RolePermissionCache) InvalidateByRoleIds(ctx context.Context, roleIds []uuid.UUID) error {
	if len(roleIds) == 0 {
		return nil
	}

	keys := make([]string, len(roleIds))
	for i, id := range roleIds {
		keys[i] = fmt.Sprintf("%s%s", rolePermissionPrefix, id.String())
	}

	pipe := c.client.Pipeline()
	for _, key := range keys {
		pipe.Del(ctx, key)
	}
	_, err := pipe.Exec(ctx)
	return err
}
