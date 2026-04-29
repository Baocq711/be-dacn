package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/seed"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type cartSeed struct {
	id     uuid.UUID
	userID uuid.UUID
	name   string
	status string
	items  []cartItemSeed
}

type cartItemSeed struct {
	variantID uuid.UUID
	quantity  int64
}

var carts = []cartSeed{
	{
		id:     seed.CartAdminID,
		userID: seed.UserAdminID,
		name:   "Giỏ hàng admin",
		status: "ACTIVE",
		items: []cartItemSeed{
			{variantID: seed.VariantIDs[0], quantity: 1},
			{variantID: seed.VariantIDs[21], quantity: 1},
		},
	},
	{
		id:     seed.CartModeratorID,
		userID: seed.UserModeratorID,
		name:   "Giỏ hàng moderator",
		status: "ACTIVE",
		items: []cartItemSeed{
			{variantID: seed.VariantIDs[90], quantity: 1},
			{variantID: seed.VariantIDs[123], quantity: 2},
		},
	},
	{
		id:     seed.CartNormalID,
		userID: seed.UserNormalID,
		name:   "Giỏ hàng chính",
		status: "ACTIVE",
		items: []cartItemSeed{
			{variantID: seed.VariantIDs[48], quantity: 2},
			{variantID: seed.VariantIDs[49], quantity: 1},
			{variantID: seed.VariantIDs[144], quantity: 1},
		},
	},
}

func main() {
	start := time.Now()
	pool := seed.ConnectDB()
	defer pool.Close()
	ctx := context.Background()

	seed.TruncateTables(ctx, pool,
		"cart_items",
		"carts",
	)

	seedCarts(ctx, pool)
	printSummary(ctx, pool, start)
}

func seedCarts(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding carts...")
	for _, cart := range carts {
		mustExec(ctx, pool, `
			INSERT INTO carts (id, user_id, name, status)
			VALUES ($1, $2, $3, $4)`,
			cart.id, cart.userID, cart.name, cart.status,
		)

		for _, item := range cart.items {
			mustExec(ctx, pool, `
				INSERT INTO cart_items (cart_id, variant_id, quantity)
				VALUES ($1, $2, $3)`,
				cart.id, item.variantID, item.quantity,
			)
		}
	}
}

func printSummary(ctx context.Context, pool *pgxpool.Pool, start time.Time) {
	tables := []string{"carts", "cart_items"}
	log.Println("═══════════════════════════════════════════")
	log.Println("       CART-SERVICE SEED COMPLETE")
	log.Println("═══════════════════════════════════════════")
	for _, table := range tables {
		var count int
		pool.QueryRow(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&count)
		log.Printf("%-16s %d", table+":", count)
	}
	log.Printf("Seed took: %s", time.Since(start))
	log.Println("═══════════════════════════════════════════")
}

func mustExec(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) {
	if _, err := pool.Exec(ctx, sql, args...); err != nil {
		log.Fatalf("seed exec failed: %v\nSQL: %s", err, sql)
	}
}
