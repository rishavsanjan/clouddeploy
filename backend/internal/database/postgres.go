package database

import (
    "context"
    "log"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"

    "clouddeploy/internal/config"
)

func ConnectDB(cfg *config.Config) *pgxpool.Pool {

    poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)

    if err != nil {
        log.Fatal("Unable to parse database URL:", err)
    }

    poolConfig.MaxConns = 10
    poolConfig.MinConns = 1
    poolConfig.MaxConnLifetime = time.Hour

    ctx, cancel := context.WithTimeout(
        context.Background(),
        15*time.Second,
    )
    defer cancel()

    pool, err := pgxpool.NewWithConfig(
        ctx,
        poolConfig,
    )

    if err != nil {
        log.Fatal("Unable to connect to Neon:", err)
    }

    if err := pool.Ping(ctx); err != nil {
        pool.Close()
        log.Fatal("Neon database connection failed:", err)
    }

    log.Println("Connected to Neon PostgreSQL successfully")

    return pool
}