package main

import (
	"context"
	"log"

	"github.com/Baocq711/be-dacn/shared/pkg/seed"
	"github.com/jackc/pgx/v5/pgxpool"
)

// userPermissions — permissions dành cho role "user"
var userPermissions = map[string]bool{
	// Auth (6)
	"auth:sign-in":          true,
	"auth:sign-up":          true,
	"auth:sign-out":         true,
	"auth:refresh-token":    true,
	"auth:change-password":  true,
	"auth:send-sign-up-otp": true,
	// User (3)
	"user:get-me":        true,
	"user:update-me":     true,
	"user:upload-avatar": true,
	// Wishlist (3)
	"wishlist:get":    true,
	"wishlist:add":    true,
	"wishlist:remove": true,
	// Address (8)
	"address:get-all-provinces":     true,
	"address:get-districts":         true,
	"address:get-wards":             true,
	"address:get-provider-location": true,
	"address:create":                true,
	"address:get":                   true,
	"address:update":                true,
	"address:delete":                true,
	// Cart (6)
	"cart:add":         true,
	"cart:get":         true,
	"cart:get-all":     true,
	"cart:update-item": true,
	"cart:remove":      true,
	"cart:clear":       true,
	// Product — read only (4)
	"product:get-all":     true,
	"product:get-by-id":   true,
	"product:get-by-slug": true,
	"product:get-by-ids":  true,
	// Category — read only (3)
	"category:get-by-id":   true,
	"category:get-by-slug": true,
	"category:list":        true,
	// Variant — read only (4)
	"variant:get-by-id":       true,
	"variant:get-by-sku":      true,
	"variant:list-by-product": true,
	"variant:get-by-ids":      true,
	// Tag — read only (4)
	"tag:get-by-id":       true,
	"tag:get-by-slug":     true,
	"tag:list":            true,
	"tag:list-by-product": true,
	// Review — read + create (4)
	"review:create":           true,
	"review:get-by-id":        true,
	"review:list-by-product":  true,
	"review:get-rating-stats": true,
	// Order user (7)
	"order:create":          true,
	"order:create-exchange": true,
	"order:create-return":   true,
	"order:get":             true,
	"order:get-relations":   true,
	"order:list-my":         true,
	"order:cancel":          true,
	// Payment user (2)
	"payment:get-by-order": true,
	"payment:retry":        true,
	// Shipment user (1)
	"shipment:get-by-order": true,
	// Inventory user (1)
	"inventory:check-stock": true,
}

// moderatorExtraPermissions — thêm cho role "moderator" (ngoài user permissions)
var moderatorExtraPermissions = map[string]bool{
	// Product management (3)
	"product:create": true,
	"product:update": true,
	"product:delete": true,
	// Category management (3)
	"category:create": true,
	"category:update": true,
	"category:delete": true,
	// Variant management (3)
	"variant:create": true,
	"variant:update": true,
	"variant:delete": true,
	// Tag management (5)
	"tag:create":         true,
	"tag:update":         true,
	"tag:delete":         true,
	"tag:add-product":    true,
	"tag:remove-product": true,
	// Review management (2)
	"review:approve": true,
	"review:delete":  true,
	// Order management (6)
	"order-mgmt:get":           true,
	"order-mgmt:get-relations": true,
	"order-mgmt:list":          true,
	"order-mgmt:update-status": true,
	"order-mgmt:soft-delete":   true,
	"order-mgmt:restore":       true,
	// Payment management (8)
	"payment-mgmt:get":           true,
	"payment-mgmt:get-by-order":  true,
	"payment-mgmt:list":          true,
	"payment-mgmt:update-method": true,
	"payment-mgmt:update-status": true,
	"payment-mgmt:retry":         true,
	"payment-mgmt:soft-delete":   true,
	"payment-mgmt:restore":       true,
	// Shipment management (8)
	"shipment-mgmt:get":             true,
	"shipment-mgmt:get-by-order":    true,
	"shipment-mgmt:get-by-tracking": true,
	"shipment-mgmt:list":            true,
	"shipment-mgmt:update-status":   true,
	"shipment-mgmt:update-tracking": true,
	"shipment-mgmt:soft-delete":     true,
	"shipment-mgmt:restore":         true,
	// Inventory management (10)
	"inventory-mgmt:get-stock-info":          true,
	"inventory-mgmt:update-stock":            true,
	"inventory-mgmt:set-low-stock-threshold": true,
	"inventory-mgmt:set-allow-pre-order":     true,
	"inventory-mgmt:list-low-stock":          true,
	"inventory-mgmt:get-movements":           true,
	"inventory-mgmt:reserve":                 true,
	"inventory-mgmt:release":                 true,
	"inventory-mgmt:deduct":                  true,
	"inventory-mgmt:return":                  true,
	// Image management (2)
	"image:upload": true,
	"image:delete": true,
}

func seedRolePermissions(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding role_permissions ...")

	var count int
	for _, p := range permissions {
		permID := permissionIDsByName[p.name]

		// admin gets ALL permissions
		_, err := pool.Exec(ctx, `
			INSERT INTO role_permissions (role_id, permission_id)
			VALUES ($1, $2)`,
			seed.RoleAdminID, permID,
		)
		if err != nil {
			log.Printf("WARN: assign admin → %s: %v", p.name, err)
		} else {
			count++
		}

		// moderator gets user + moderator extra permissions
		if userPermissions[p.name] || moderatorExtraPermissions[p.name] {
			_, err := pool.Exec(ctx, `
				INSERT INTO role_permissions (role_id, permission_id)
				VALUES ($1, $2)`,
				seed.RoleModeratorID, permID,
			)
			if err != nil {
				log.Printf("WARN: assign moderator → %s: %v", p.name, err)
			} else {
				count++
			}
		}

		// user gets only user permissions
		if userPermissions[p.name] {
			_, err := pool.Exec(ctx, `
				INSERT INTO role_permissions (role_id, permission_id)
				VALUES ($1, $2)`,
				seed.RoleUserID, permID,
			)
			if err != nil {
				log.Printf("WARN: assign user → %s: %v", p.name, err)
			} else {
				count++
			}
		}
	}
	log.Printf("Seeded %d role_permission entries", count)
}
