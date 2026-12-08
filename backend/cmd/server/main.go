package main

import (
    "log"

    "github.com/gin-gonic/gin"
    "github.com/gin-contrib/cors"

    "clouddeploy/internal/config"
    "clouddeploy/internal/database"
    "clouddeploy/internal/routes"
)

func main() {

    cfg := config.LoadConfig()

    if cfg.JWTSecret == "" {
        log.Fatal("JWT_SECRET is required")
    }

    db := database.ConnectDB(cfg)
    defer db.Close()

    router := gin.Default()

    router.Use(cors.New(cors.Config{
        AllowOrigins: []string{
            "http://localhost:3000",
        },
        AllowMethods: []string{
            "GET", "POST", "PUT", "DELETE", "OPTIONS",
        },
        AllowHeaders: []string{
            "Origin",
            "Content-Type",
            "Authorization",
        },
    }))

    routes.SetupRoutes(router, db, cfg)

    log.Println("CloudDeploy backend running on port", cfg.AppPort)

    if err := router.Run(":" + cfg.AppPort); err != nil {
        log.Fatal(err)
    }
}