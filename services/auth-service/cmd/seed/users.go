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

func bp(s string) uuid.UUID { return uuid.MustParse(s) }

func users() []userSeed {
	return append([]userSeed{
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
	}, bulkUsers...)
}

// bulkUsers — 50 tài khoản test cho admin list/pagination/filter theo role.
// IDs giữ riêng trong file này vì không service nào khác tham chiếu.
var bulkUsers = []userSeed{
	// ─── SUPER_ADMIN extras (2) ────────────────────────────────────────
	{bp("019d90d4-0001-7a01-8001-000000000001"), bp("019d90d5-0001-7b01-8001-000000000001"), "superadmin01@dacn.local", "Password@123", "Bùi Quang Hưng", "0911100001", "male", "1982-04-18", true, true, seed.RoleSuperAdminID},
	{bp("019d90d4-0002-7a02-8001-000000000002"), bp("019d90d5-0002-7b02-8001-000000000002"), "superadmin02@dacn.local", "Password@123", "Phạm Thị Lan Anh", "0911100002", "female", "1985-09-23", true, true, seed.RoleSuperAdminID},

	// ─── ADMIN (8) ─────────────────────────────────────────────────────
	{bp("019d90d4-0010-7a10-8001-000000000010"), bp("019d90d5-0010-7b10-8001-000000000010"), "admin01@dacn.local", "Password@123", "Nguyễn Văn An", "0912200001", "male", "1985-03-12", true, true, seed.RoleAdminID},
	{bp("019d90d4-0011-7a11-8001-000000000011"), bp("019d90d5-0011-7b11-8001-000000000011"), "admin02@dacn.local", "Password@123", "Trần Thị Bích", "0912200002", "female", "1987-07-22", true, true, seed.RoleAdminID},
	{bp("019d90d4-0012-7a12-8001-000000000012"), bp("019d90d5-0012-7b12-8001-000000000012"), "admin03@dacn.local", "Password@123", "Lê Hoàng Cường", "0912200003", "male", "1984-11-08", true, true, seed.RoleAdminID},
	{bp("019d90d4-0013-7a13-8001-000000000013"), bp("019d90d5-0013-7b13-8001-000000000013"), "admin04@dacn.local", "Password@123", "Phạm Thị Dung", "0912200004", "female", "1986-05-30", true, true, seed.RoleAdminID},
	{bp("019d90d4-0014-7a14-8001-000000000014"), bp("019d90d5-0014-7b14-8001-000000000014"), "admin05@dacn.local", "Password@123", "Hoàng Đức Mạnh", "0912200005", "male", "1983-08-14", true, false, seed.RoleAdminID},
	{bp("019d90d4-0015-7a15-8001-000000000015"), bp("019d90d5-0015-7b15-8001-000000000015"), "admin06@dacn.local", "Password@123", "Vũ Thị Hằng", "0912200006", "female", "1988-12-03", true, true, seed.RoleAdminID},
	{bp("019d90d4-0016-7a16-8001-000000000016"), bp("019d90d5-0016-7b16-8001-000000000016"), "admin07@dacn.local", "Password@123", "Đặng Quang Khải", "0912200007", "male", "1982-06-25", true, true, seed.RoleAdminID},
	{bp("019d90d4-0017-7a17-8001-000000000017"), bp("019d90d5-0017-7b17-8001-000000000017"), "admin08@dacn.local", "Password@123", "Ngô Thị Hồng Nhung", "0912200008", "female", "1989-02-17", false, true, seed.RoleAdminID},

	// ─── STAFF (15) ────────────────────────────────────────────────────
	{bp("019d90d4-0020-7a20-8001-000000000020"), bp("019d90d5-0020-7b20-8001-000000000020"), "staff01@dacn.local", "Password@123", "Nguyễn Minh Tuấn", "0913300001", "male", "1992-04-08", true, true, seed.RoleStaffID},
	{bp("019d90d4-0021-7a21-8001-000000000021"), bp("019d90d5-0021-7b21-8001-000000000021"), "staff02@dacn.local", "Password@123", "Trần Hữu Phước", "0913300002", "male", "1991-09-19", true, true, seed.RoleStaffID},
	{bp("019d90d4-0022-7a22-8001-000000000022"), bp("019d90d5-0022-7b22-8001-000000000022"), "staff03@dacn.local", "Password@123", "Lê Thị Hà", "0913300003", "female", "1993-03-25", true, true, seed.RoleStaffID},
	{bp("019d90d4-0023-7a23-8001-000000000023"), bp("019d90d5-0023-7b23-8001-000000000023"), "staff04@dacn.local", "Password@123", "Phạm Văn Long", "0913300004", "male", "1990-11-12", true, false, seed.RoleStaffID},
	{bp("019d90d4-0024-7a24-8001-000000000024"), bp("019d90d5-0024-7b24-8001-000000000024"), "staff05@dacn.local", "Password@123", "Hoàng Thị Mai", "0913300005", "female", "1994-07-04", true, true, seed.RoleStaffID},
	{bp("019d90d4-0025-7a25-8001-000000000025"), bp("019d90d5-0025-7b25-8001-000000000025"), "staff06@dacn.local", "Password@123", "Vũ Quốc Huy", "0913300006", "male", "1991-02-28", false, true, seed.RoleStaffID},
	{bp("019d90d4-0026-7a26-8001-000000000026"), bp("019d90d5-0026-7b26-8001-000000000026"), "staff07@dacn.local", "Password@123", "Đặng Thị Linh", "0913300007", "female", "1993-10-16", true, true, seed.RoleStaffID},
	{bp("019d90d4-0027-7a27-8001-000000000027"), bp("019d90d5-0027-7b27-8001-000000000027"), "staff08@dacn.local", "Password@123", "Bùi Anh Tú", "0913300008", "male", "1992-05-21", true, true, seed.RoleStaffID},
	{bp("019d90d4-0028-7a28-8001-000000000028"), bp("019d90d5-0028-7b28-8001-000000000028"), "staff09@dacn.local", "Password@123", "Đỗ Thị Hương", "0913300009", "female", "1990-08-09", true, false, seed.RoleStaffID},
	{bp("019d90d4-0029-7a29-8001-000000000029"), bp("019d90d5-0029-7b29-8001-000000000029"), "staff10@dacn.local", "Password@123", "Hồ Văn Phong", "0913300010", "male", "1991-12-15", true, true, seed.RoleStaffID},
	{bp("019d90d4-002a-7a2a-8001-00000000002a"), bp("019d90d5-002a-7b2a-8001-00000000002a"), "staff11@dacn.local", "Password@123", "Ngô Thị Phương", "0913300011", "female", "1993-06-27", true, true, seed.RoleStaffID},
	{bp("019d90d4-002b-7a2b-8001-00000000002b"), bp("019d90d5-002b-7b2b-8001-00000000002b"), "staff12@dacn.local", "Password@123", "Dương Tuấn Kiệt", "0913300012", "male", "1992-01-31", true, true, seed.RoleStaffID},
	{bp("019d90d4-002c-7a2c-8001-00000000002c"), bp("019d90d5-002c-7b2c-8001-00000000002c"), "staff13@dacn.local", "Password@123", "Lý Thị Ngọc", "0913300013", "female", "1994-09-14", false, true, seed.RoleStaffID},
	{bp("019d90d4-002d-7a2d-8001-00000000002d"), bp("019d90d5-002d-7b2d-8001-00000000002d"), "staff14@dacn.local", "Password@123", "Vũ Hồng Sơn", "0913300014", "male", "1990-04-23", true, false, seed.RoleStaffID},
	{bp("019d90d4-002e-7a2e-8001-00000000002e"), bp("019d90d5-002e-7b2e-8001-00000000002e"), "staff15@dacn.local", "Password@123", "Phan Thị Trang", "0913300015", "female", "1993-11-05", true, true, seed.RoleStaffID},

	// ─── USER (25) ─────────────────────────────────────────────────────
	{bp("019d90d4-0030-7a30-8001-000000000030"), bp("019d90d5-0030-7b30-8001-000000000030"), "user01@dacn.local", "Password@123", "Nguyễn Thị Lan", "0914400001", "female", "1996-03-18", true, true, seed.RoleUserID},
	{bp("019d90d4-0031-7a31-8001-000000000031"), bp("019d90d5-0031-7b31-8001-000000000031"), "user02@dacn.local", "Password@123", "Trần Văn Bảo", "0914400002", "male", "1995-07-04", true, false, seed.RoleUserID},
	{bp("019d90d4-0032-7a32-8001-000000000032"), bp("019d90d5-0032-7b32-8001-000000000032"), "user03@dacn.local", "Password@123", "Lê Thị Hoa", "0914400003", "female", "1997-11-22", false, true, seed.RoleUserID},
	{bp("019d90d4-0033-7a33-8001-000000000033"), bp("019d90d5-0033-7b33-8001-000000000033"), "user04@dacn.local", "Password@123", "Phạm Hoàng Nam", "0914400004", "male", "1998-02-14", true, true, seed.RoleUserID},
	{bp("019d90d4-0034-7a34-8001-000000000034"), bp("019d90d5-0034-7b34-8001-000000000034"), "user05@dacn.local", "Password@123", "Hoàng Thị Ngân", "0914400005", "female", "1996-09-08", true, false, seed.RoleUserID},
	{bp("019d90d4-0035-7a35-8001-000000000035"), bp("019d90d5-0035-7b35-8001-000000000035"), "user06@dacn.local", "Password@123", "Vũ Đình Quang", "0914400006", "male", "1995-12-25", true, true, seed.RoleUserID},
	{bp("019d90d4-0036-7a36-8001-000000000036"), bp("019d90d5-0036-7b36-8001-000000000036"), "user07@dacn.local", "Password@123", "Đặng Thị Yến", "0914400007", "female", "1997-04-11", false, false, seed.RoleUserID},
	{bp("019d90d4-0037-7a37-8001-000000000037"), bp("019d90d5-0037-7b37-8001-000000000037"), "user08@dacn.local", "Password@123", "Bùi Trọng Hiếu", "0914400008", "male", "1998-08-30", true, true, seed.RoleUserID},
	{bp("019d90d4-0038-7a38-8001-000000000038"), bp("019d90d5-0038-7b38-8001-000000000038"), "user09@dacn.local", "Password@123", "Đỗ Thị Quỳnh", "0914400009", "female", "1996-06-17", true, true, seed.RoleUserID},
	{bp("019d90d4-0039-7a39-8001-000000000039"), bp("019d90d5-0039-7b39-8001-000000000039"), "user10@dacn.local", "Password@123", "Hồ Trí Dũng", "0914400010", "male", "1995-10-20", true, false, seed.RoleUserID},
	{bp("019d90d4-003a-7a3a-8001-00000000003a"), bp("019d90d5-003a-7b3a-8001-00000000003a"), "user11@dacn.local", "Password@123", "Ngô Thị Thảo", "0914400011", "female", "1999-01-09", true, true, seed.RoleUserID},
	{bp("019d90d4-003b-7a3b-8001-00000000003b"), bp("019d90d5-003b-7b3b-8001-00000000003b"), "user12@dacn.local", "Password@123", "Dương Văn Hải", "0914400012", "male", "1997-05-13", true, true, seed.RoleUserID},
	{bp("019d90d4-003c-7a3c-8001-00000000003c"), bp("019d90d5-003c-7b3c-8001-00000000003c"), "user13@dacn.local", "Password@123", "Lý Thị Vân", "0914400013", "female", "1996-08-26", false, true, seed.RoleUserID},
	{bp("019d90d4-003d-7a3d-8001-00000000003d"), bp("019d90d5-003d-7b3d-8001-00000000003d"), "user14@dacn.local", "Password@123", "Phan Đức Thắng", "0914400014", "male", "1998-11-30", true, false, seed.RoleUserID},
	{bp("019d90d4-003e-7a3e-8001-00000000003e"), bp("019d90d5-003e-7b3e-8001-00000000003e"), "user15@dacn.local", "Password@123", "Trịnh Thị Mỹ", "0914400015", "female", "1995-04-15", true, true, seed.RoleUserID},
	{bp("019d90d4-003f-7a3f-8001-00000000003f"), bp("019d90d5-003f-7b3f-8001-00000000003f"), "user16@dacn.local", "Password@123", "Trương Văn Thành", "0914400016", "male", "1997-07-08", true, true, seed.RoleUserID},
	{bp("019d90d4-0040-7a40-8001-000000000040"), bp("019d90d5-0040-7b40-8001-000000000040"), "user17@dacn.local", "Password@123", "Đinh Thị Hiền", "0914400017", "female", "1998-03-21", false, false, seed.RoleUserID},
	{bp("019d90d4-0041-7a41-8001-000000000041"), bp("019d90d5-0041-7b41-8001-000000000041"), "user18@dacn.local", "Password@123", "Mai Văn Tùng", "0914400018", "male", "1996-12-14", true, true, seed.RoleUserID},
	{bp("019d90d4-0042-7a42-8001-000000000042"), bp("019d90d5-0042-7b42-8001-000000000042"), "user19@dacn.local", "Password@123", "Cao Thị Diễm", "0914400019", "female", "1995-09-02", true, false, seed.RoleUserID},
	{bp("019d90d4-0043-7a43-8001-000000000043"), bp("019d90d5-0043-7b43-8001-000000000043"), "user20@dacn.local", "Password@123", "Tô Hoàng Phúc", "0914400020", "male", "1997-06-28", true, true, seed.RoleUserID},
	{bp("019d90d4-0044-7a44-8001-000000000044"), bp("019d90d5-0044-7b44-8001-000000000044"), "user21@dacn.local", "Password@123", "Hà Thị Vy", "0914400021", "female", "2000-02-19", true, true, seed.RoleUserID},
	{bp("019d90d4-0045-7a45-8001-000000000045"), bp("019d90d5-0045-7b45-8001-000000000045"), "user22@dacn.local", "Password@123", "Lưu Văn Khôi", "0914400022", "male", "1996-10-07", false, true, seed.RoleUserID},
	{bp("019d90d4-0046-7a46-8001-000000000046"), bp("019d90d5-0046-7b46-8001-000000000046"), "user23@dacn.local", "Password@123", "Tống Thị Kim", "0914400023", "female", "1998-05-23", true, false, seed.RoleUserID},
	{bp("019d90d4-0047-7a47-8001-000000000047"), bp("019d90d5-0047-7b47-8001-000000000047"), "user24@dacn.local", "Password@123", "Châu Tuấn Anh", "0914400024", "male", "1995-12-12", true, true, seed.RoleUserID},
	{bp("019d90d4-0048-7a48-8001-000000000048"), bp("019d90d5-0048-7b48-8001-000000000048"), "user25@dacn.local", "Password@123", "Diệp Thị Hoài", "0914400025", "female", "1999-08-04", true, true, seed.RoleUserID},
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
