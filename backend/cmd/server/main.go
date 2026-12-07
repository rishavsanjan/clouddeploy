package main

import (
    "log"

    "github.com/gin-gonic/gin"

    "clouddeploy/internal/config"
    "clouddeploy/internal/database"
    "clouddeploy/internal/routes"
)

func main() {

    cfg := config.LoadConfig()

    db := database.ConnectDB(cfg)
    defer db.Close()

    router := gin.Default()

    routes.SetupRoutes(router, db, cfg)

    log.Println("CloudDeploy backend running on port", cfg.AppPort)

    err := router.Run(":" + cfg.AppPort)

    if err != nil {
        log.Fatal("Failed to start server:", err)
    }
}