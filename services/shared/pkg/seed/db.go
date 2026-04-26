package seed

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// ConnectDB loads .env and returns a pgxpool.Pool.
func ConnectDB() *pgxpool.Pool {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatal("Lỗi không thể load file .env")
	}

	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		os.Getenv("DATABASE_USER"), os.Getenv("DATABASE_PASSWORD"),
		os.Getenv("DATABASE_HOST"), os.Getenv("DATABASE_PORT"),
		os.Getenv("DATABASE_NAME"), os.Getenv("DATABASE_SSLMODE"),
	)
	log.Printf("Connecting to %s", os.Getenv("DATABASE_NAME"))

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Cannot connect to database: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Cannot ping database: %v", err)
	}
	log.Println("Connected to database")
	return pool
}

// TruncateTables truncates the given tables with CASCADE for idempotent re-seeding.
func TruncateTables(ctx context.Context, pool *pgxpool.Pool, tables ...string) {
	query := fmt.Sprintf("TRUNCATE %s CASCADE", strings.Join(tables, ", "))
	log.Printf("Cleaning: %s", query)
	if _, err := pool.Exec(ctx, query); err != nil {
		log.Fatalf("Failed to truncate tables: %v", err)
	}
	log.Println("Cleaned all tables")
}
