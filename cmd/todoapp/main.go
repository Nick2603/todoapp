package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/todoapp/internal/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	dbURL := getEnv("DATABASE_URL", "postgres://todoapp:todoapp@localhost:5432/todoapp?sslmode=disable")

	serverAddr := getEnv("SERVER_ADDR", ":8080")

	pool, err := connectDB(dbURL)

	if err != nil {
		logger.Error("failed to connect to database", "error", err)

		os.Exit(1)
	}

	defer pool.Close()

	logger.Info("connected to database")

	srv := server.NewServer(pool, serverAddr, logger)
	if err := srv.Run(); err != nil {
		logger.Error("server error", "error", err)

		os.Exit(1)
	}
}

func connectDB(url string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse db config: %w", err)
	}

	config.MaxConns = 10
	config.MinConns = 2
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return pool, nil
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}

	return fallback
}
