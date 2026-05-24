package main

import (
	"context"
	"log"

	"github.com/Baocq711/be-dacn/shared/pkg/seed"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var userPermissionCodes = map[string]bool{
	"auth:read":             true,
	"auth:update":           true,
	"user:read":             true,
	"user:update":           true,
	"wishlist:read":         true,
	"wishlist:update":       true,
	"address:read":          true,
	"address:create":        true,
	"address:update":        true,
	"address:delete":        true,
	"cart:read":             true,
	"cart:update":           true,
	"product:read":          true,
	"product:list":          true,
	"category:read":         true,
	"category:list":         true,
	"variant:read":          true,
	"variant:list":          true,
	"tag:read":              true,
	"tag:list":              true,
	"review:create":         true,
	"review:read":           true,
	"review:list":           true,
	"review:upload_image":   true,
	"order:create":          true,
	"order:read":            true,
	"payment:read":          true,
	"payment:retry":         true,
	"shipment:read":         true,
	"inventory:check_stock": true,
	"promotion:read":        true,
	"promotion:validate":    true,
	"flash_sale:read":       true,
	"bulk_discount:read":    true,
	"loyalty:read":          true,
	"loyalty:list":          true,
	"return:create":         true,
	"return:read":           true,
	"return:cancel":         true,
}

var staffExtraPermissionCodes = map[string]bool{
	"product:create":                    true,
	"product:update":                    true,
	"product:delete":                    true,
	"category:create":                   true,
	"category:update":                   true,
	"category:delete":                   true,
	"variant:create":                    true,
	"variant:update":                    true,
	"variant:delete":                    true,
	"tag:create":                        true,
	"tag:update":                        true,
	"tag:delete":                        true,
	"tag:assign":                        true,
	"tag:unassign":                      true,
	"review:moderate":                   true,
	"review:delete":                     true,
	"order:list":                        true,
	"order:update_status":               true,
	"payment:list":                      true,
	"payment:update_method":             true,
	"payment:update_status":             true,
	"payment:refund":                    true,
	"shipment:list":                     true,
	"shipment:update":                   true,
	"shipment:update_status":            true,
	"shipment:update_tracking":          true,
	"inventory:read":                    true,
	"inventory:update":                  true,
	"inventory:update_stock":            true,
	"inventory:set_low_stock_threshold": true,
	"inventory:set_allow_pre_order":     true,
	"inventory:reserve":                 true,
	"inventory:release":                 true,
	"inventory:deduct":                  true,
	"inventory:return":                  true,
	"promotion:create":                  true,
	"promotion:list":                    true,
	"promotion:update":                  true,
	"promotion:delete":                  true,
	"promotion:read_usage_stats":        true,
	"flash_sale:create":                 true,
	"flash_sale:list":                   true,
	"flash_sale:update":                 true,
	"flash_sale:delete":                 true,
	"bulk_discount:create":              true,
	"bulk_discount:list":                true,
	"bulk_discount:update":              true,
	"bulk_discount:delete":              true,
	"loyalty:adjust":                    true,
	"image:upload":                      true,
	"image:delete":                      true,
	"return:list":                       true,
	"return:approve":                    true,
	"return:reject":                     true,
	"return:confirm_received":           true,
	"return:refund":                     true,
}

var adminExtraPermissionCodes = map[string]bool{
	"role:read":        true,
	"role:list":        true,
	"role:list_users":  true,
	"user:list":        true,
	"user:create":      true,
	"user:delete":      true,
	"user:assign_role": true,
	"order:delete":     true,
	"order:restore":    true,
	"payment:delete":   true,
	"payment:restore":  true,
	"shipment:delete":  true,
	"shipment:restore": true,
}

func seedRolePermissions(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding role_permissions ...")

	count := 0
	for _, p := range permissions {
		code := permissionCode(p.resource, p.action)
		permissionID := permissionIDsByCode[code]

		if assignPermission(ctx, pool, seed.RoleSuperAdminID, permissionID, code, "SUPER_ADMIN") {
			count++
		}

		if userPermissionCodes[code] || staffExtraPermissionCodes[code] || adminExtraPermissionCodes[code] {
			if assignPermission(ctx, pool, seed.RoleAdminID, permissionID, code, "ADMIN") {
				count++
			}
		}

		if userPermissionCodes[code] || staffExtraPermissionCodes[code] {
			if assignPermission(ctx, pool, seed.RoleStaffID, permissionID, code, "STAFF") {
				count++
			}
		}

		if userPermissionCodes[code] {
			if assignPermission(ctx, pool, seed.RoleUserID, permissionID, code, "USER") {
				count++
			}
		}
	}

	log.Printf("Seeded %d role_permission entries", count)
}

func assignPermission(ctx context.Context, pool *pgxpool.Pool, roleID uuid.UUID, permissionID uuid.UUID, code string, roleCode string) bool {
	_, err := pool.Exec(ctx, `
		INSERT INTO role_permissions (role_id, permission_id)
		VALUES ($1, $2)`, roleID, permissionID)
	if err != nil {
		log.Printf("WARN: assign %s → %s: %v", roleCode, code, err)
		return false
	}
	return true
}
