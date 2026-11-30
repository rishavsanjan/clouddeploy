package database

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"

    "clouddeploy/internal/config"
)

func ConnectDB(cfg *config.Config) *pgxpool.Pool {

    connectionString := fmt.Sprintf(
        "postgres://%s:%s@%s:%s/%s?sslmode=%s",
        cfg.DBUser,
        cfg.DBPassword,
        cfg.DBHost,
        cfg.DBPort,
        cfg.DBName,
        cfg.DBSSLMode,
    )

    poolConfig, err := pgxpool.ParseConfig(connectionString)

    if err != nil {
        log.Fatal("Unable to parse database configuration:", err)
    }

    poolConfig.MaxConns = 10
    poolConfig.MinConns = 2
    poolConfig.MaxConnLifetime = time.Hour

    ctx, cancel := context.WithTimeout(
        context.Background(),
        5*time.Second,
    )
    defer cancel()

    pool, err := pgxpool.NewWithConfig(ctx, poolConfig)

    if err != nil {
        log.Fatal("Unable to connect to PostgreSQL:", err)
    }

    if err := pool.Ping(ctx); err != nil {
        pool.Close()
        log.Fatal("Unable to ping PostgreSQL:", err)
    }

    log.Println("Connected to PostgreSQL successfully")

    return pool
}