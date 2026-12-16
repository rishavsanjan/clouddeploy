package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"clouddeploy/internal/config"
	"clouddeploy/internal/handlers"
	"clouddeploy/internal/middleware"
)

func SetupRoutes(
	router *gin.Engine,
	db *pgxpool.Pool,
	cfg *config.Config,
) {

	authHandler := handlers.NewAuthHandler(db, cfg)
	appHandler := handlers.NewApplicationHandler(db)
	githubHandler := handlers.NewGitHubHandler(db, cfg)
	githubRepositoryHandler := handlers.NewGitHubRepositoryHandler(db, cfg)
	githubBranchHandler := handlers.NewGitHubBranchHandler(db, cfg)
	deploymentConfigHandler := handlers.NewDeploymentConfigHandler(db, cfg)
	serviceHandler := handlers.NewServiceHandler(db)

	router.GET("/api/github/callback", githubHandler.Callback)
	router.GET("/api/health", handlers.HealthCheck(db))

	auth := router.Group("/api/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	protected := router.Group("/api")

	protected.Use(middleware.AuthMiddleware(cfg))

	{
		protected.POST("/apps", appHandler.CreateApplication)
		protected.GET("/apps", appHandler.GetApplications)
		protected.GET("/apps/:id", appHandler.GetApplication)
		protected.DELETE("/apps/:id", appHandler.DeleteApplication)
		protected.POST("/github/install", githubHandler.StartInstallation)
		protected.GET("/github/repositories", githubRepositoryHandler.GetRepositories)
		protected.GET("/github/repositories/:owner/:repo/branches", githubBranchHandler.GetBranches)
		protected.POST("/apps/:id/config/validate", deploymentConfigHandler.ValidateConfig)
		protected.POST("/apps/:id/config/sync", deploymentConfigHandler.SyncConfig)
		protected.GET("/apps/:id/services",serviceHandler.GetServices,)
	}

}
