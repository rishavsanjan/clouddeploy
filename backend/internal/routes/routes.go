package routes

import (
    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5/pgxpool"

    "clouddeploy/internal/handlers"
)

func SetupRoutes(
    router *gin.Engine,
    db *pgxpool.Pool,
) {

    api := router.Group("/api")

    {
        api.GET("/health", handlers.HealthCheck(db))
    }
}