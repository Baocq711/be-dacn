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
		"role_permissions",
		"permissions",
		"notification_settings",
		"point_transactions",
		"wishlists",
		"refresh_tokens",
		"email_otp",
		"auth",
		"users",
		"roles",
	)

	seedRoles(ctx, pool)
	seedUsers(ctx, pool)
	seedPermissions(ctx, pool)
	seedRolePermissions(ctx, pool)

	var roleCount, userCount, authCount, permissionCount, rolePermissionCount, notificationSettingCount, wishlistCount, pointTransactionCount int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM roles`).Scan(&roleCount)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE deleted_at IS NULL`).Scan(&userCount)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth WHERE deleted_at IS NULL`).Scan(&authCount)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM permissions`).Scan(&permissionCount)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM role_permissions`).Scan(&rolePermissionCount)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM notification_settings`).Scan(&notificationSettingCount)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM wishlists`).Scan(&wishlistCount)
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM point_transactions`).Scan(&pointTransactionCount)

	log.Println("═══════════════════════════════════════════")
	log.Println("       AUTH-SERVICE SEED COMPLETE")
	log.Println("═══════════════════════════════════════════")
	log.Printf("Roles:                  %d", roleCount)
	log.Printf("Users:                  %d", userCount)
	log.Printf("Auth records:           %d", authCount)
	log.Printf("Permissions:            %d", permissionCount)
	log.Printf("Role-Permissions:       %d", rolePermissionCount)
	log.Printf("Notification Settings:  %d", notificationSettingCount)
	log.Printf("Wishlists:              %d", wishlistCount)
	log.Printf("Point Transactions:     %d", pointTransactionCount)
	log.Printf("Password for all users: Password@123")
	log.Printf("Seed took:              %s", time.Since(start))
	log.Println("═══════════════════════════════════════════")
}
