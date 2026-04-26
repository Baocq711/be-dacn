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
	name        string
	description string
}

var roles = []roleSeed{
	{seed.RoleAdminID, "admin", "Quản trị viên hệ thống, toàn quyền"},
	{seed.RoleModeratorID, "moderator", "Quản lý sản phẩm, đơn hàng"},
	{seed.RoleUserID, "user", "Người dùng thông thường"},
}

func seedRoles(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding roles ...")
	for _, r := range roles {
		_, err := pool.Exec(ctx, `
			INSERT INTO roles (id, name, description)
			VALUES ($1, $2, $3)`,
			r.id, r.name, r.description,
		)
		if err != nil {
			log.Printf("WARN: insert role %s: %v", r.name, err)
		}
	}
	log.Printf("Seeded %d roles", len(roles))
}
