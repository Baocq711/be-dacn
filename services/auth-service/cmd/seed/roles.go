package main

import (
	"context"
	"log"

	"github.com/Baocq711/be-dacn/shared/pkg/seed"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type roleSeed struct {
	id          uuid.UUID
	code        string
	name        string
	description string
	isSystem    bool
	isActive    bool
}

var roles = []roleSeed{
	{seed.RoleSuperAdminID, "SUPER_ADMIN", "Super Admin", "Tài khoản quản trị cao nhất, có quyền quản lý role và permission", true, true},
	{seed.RoleAdminID, "ADMIN", "Admin", "Quản trị viên hệ thống", true, true},
	{seed.RoleStaffID, "STAFF", "Staff", "Nhân viên vận hành", true, true},
	{seed.RoleUserID, "USER", "User", "Người dùng thông thường", true, true},
}

func seedRoles(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding roles ...")
	for _, r := range roles {
		_, err := pool.Exec(ctx, `
			INSERT INTO roles (id, code, name, description, is_system, is_active)
			VALUES ($1, $2::TEXT, $3, $4, $5, $6)`,
			r.id, r.code, r.name, r.description, r.isSystem, r.isActive,
		)
		if err != nil {
			log.Printf("WARN: insert role %s: %v", r.code, err)
		}
	}
	log.Printf("Seeded %d roles", len(roles))
}
