package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/Baocq711/be-dacn/shared/pkg/seed"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/hasher"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userSeed struct {
	id            uuid.UUID
	authID        uuid.UUID
	email         string
	password      string
	name          string
	phone         string
	gender        string
	dateOfBirth   string
	emailVerified bool
	phoneVerified bool
	roleID        uuid.UUID
}

func users() []userSeed {
	return []userSeed{
		{
			id:            seed.UserSuperAdminID,
			authID:        seed.AuthSuperAdminID,
			email:         envOrDefault("SEED_SUPER_ADMIN_EMAIL", "superadmin@gmail.com"),
			password:      envOrDefault("SEED_SUPER_ADMIN_PASSWORD", "Password@123"),
			name:          envOrDefault("SEED_SUPER_ADMIN_NAME", "Super Admin"),
			phone:         envOrDefault("SEED_SUPER_ADMIN_PHONE", "0900000000"),
			gender:        "male",
			dateOfBirth:   "1990-01-01",
			emailVerified: true,
			phoneVerified: true,
			roleID:        seed.RoleSuperAdminID,
		},
		{seed.UserAdminID, seed.AuthAdminID, "admin@gmail.com", "Password@123", "Admin", "0901234567", "male", "1990-01-01", true, true, seed.RoleAdminID},
		{seed.UserStaffID, seed.AuthStaffID, "staff@gmail.com", "Password@123", "Staff", "0912345678", "male", "1992-06-15", true, true, seed.RoleStaffID},
		{seed.UserNormalID, seed.AuthNormalID, "user@gmail.com", "Password@123", "User", "0923456789", "female", "1995-03-20", true, false, seed.RoleUserID},
	}
}

func envOrDefault(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func avatarUrl(name string) string {
	var initials strings.Builder
	words := []rune(name)
	count := 0
	prev := ' '
	for _, r := range words {
		if prev == ' ' && r != ' ' && count < 2 {
			initials.WriteString(string(r))
			count++
		}
		prev = r
	}
	colors := []string{"7C3AED", "2563EB", "DC2626", "059669", "D97706", "DB2777", "4F46E5", "0891B2"}
	idx := int(name[0]+name[len(name)-1]) % len(colors)
	return fmt.Sprintf("https://placehold.co/200x200/%s/FFF?text=%s", colors[idx], initials.String())
}

func seedUsers(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding users, auth, and notification_settings ...")
	h, err := hasher.NewHasher(hasher.DefaultConfig())
	if err != nil {
		log.Fatalf("hasher error: %v", err)
	}

	for _, u := range users() {
		passwordHash, err := h.HashPassword(u.password)
		if err != nil {
			log.Fatalf("hash password for %s: %v", u.email, err)
		}

		avatar := avatarUrl(u.name)

		_, err = pool.Exec(ctx, `
			INSERT INTO users (id, email, name, phone, avatar, date_of_birth, gender, email_verified, phone_verified, role_id)
			VALUES ($1, $2, $3, $4, $5, $6::date, $7::gender, $8, $9, $10)`,
			u.id, u.email, u.name, u.phone, avatar, u.dateOfBirth, u.gender, u.emailVerified, u.phoneVerified, u.roleID,
		)
		if err != nil {
			log.Printf("WARN: insert user %s: %v", u.email, err)
		}

		_, err = pool.Exec(ctx, `
			INSERT INTO auth (id, user_id, password_hash, provider)
			VALUES ($1, $2, $3, 'local')`,
			u.authID, u.id, passwordHash,
		)
		if err != nil {
			log.Printf("WARN: insert auth for %s: %v", u.email, err)
		}

		_, err = pool.Exec(ctx, `
			INSERT INTO notification_settings (user_id)
			VALUES ($1)`,
			u.id,
		)
		if err != nil {
			log.Printf("WARN: insert notification_settings for %s: %v", u.email, err)
		}
	}
	log.Printf("Seeded %d users + auth + notification_settings", len(users()))
}
