package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5/pgxpool"
)

func HealthCheck(db *pgxpool.Pool) gin.HandlerFunc {

    return func(c *gin.Context) {

        ctx := c.Request.Context()

        err := db.Ping(ctx)

        if err != nil {

            c.JSON(http.StatusServiceUnavailable, gin.H{
                "status":   "unhealthy",
                "database": "disconnected",
            })

            return
        }

        c.JSON(http.StatusOK, gin.H{
            "status":   "healthy",
            "database": "connected",
            "service":  "clouddeploy-backend",
        })
    }
}