package main

import (
	"context"
	"log"
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/seed"
)

func main() {
	start := time.Now()

	pool := seed.ConnectDB()
	defer pool.Close()
	ctx := context.Background()

	seed.TruncateTables(ctx, pool,
		"role_permissions", "permissions", "notification_settings",
		"wishlists", "auth", "users", "roles",
	)

	seedRoles(ctx, pool)
	seedUsers(ctx, pool)
	seedPermissions(ctx, pool)
	seedRolePermissions(ctx, pool)

	// ── Summary ──
	var roleCount, userCount, authCount, permCount, rpCount, nsCount int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM roles`).Scan(&roleCount)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE deleted_at IS NULL`).Scan(&userCount)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth WHERE deleted_at IS NULL`).Scan(&authCount)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM permissions`).Scan(&permCount)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM role_permissions`).Scan(&rpCount)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM notification_settings`).Scan(&nsCount)

	log.Println("═══════════════════════════════════════════")
	log.Println("       AUTH-SERVICE SEED COMPLETE")
	log.Println("═══════════════════════════════════════════")
	log.Printf("Roles:              %d", roleCount)
	log.Printf("Users:              %d", userCount)
	log.Printf("Auth records:       %d", authCount)
	log.Printf("Permissions:        %d", permCount)
	log.Printf("Role-Permissions:   %d", rpCount)
	log.Printf("Notification:       %d", nsCount)
	log.Printf("Password for all:   Password@123")
	log.Printf("Seed took:          %s", time.Since(start))
	log.Println("═══════════════════════════════════════════")
}
