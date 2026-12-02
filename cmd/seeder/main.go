package main

import (
	"articlesvc-kd7/internal/config"
	"articlesvc-kd7/internal/seeder"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// Load configuration.
	cfg := config.LoadConfig()

	databaseURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		cfg.DBSSLMode,
	)

	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not configured")
	}

	// Create context.
	ctx := context.Background()

	// Connect to PostgreSQL.
	pool, err := pgxpool.New(ctx, databaseURL)

	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	defer pool.Close()

	// Check database connection.
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}

	fmt.Println("Connected to PostgreSQL successfully.")

	// Configure connection pool.
	pool.Config().MaxConns = 5

	// Run seeder.
	start := time.Now()

	if err := seeder.RunSeeder(ctx, pool); err != nil {
		log.Fatalf("Seeder failed: %v", err)
	}

	fmt.Printf(
		"\nExecution time: %s\n",
		time.Since(start),
	)
}
