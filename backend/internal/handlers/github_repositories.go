package handlers

import (
	"net/http"
	"os"
	"clouddeploy/internal/config"
	githubclient "clouddeploy/internal/github"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type GitHubRepositoryHandler struct {
	DB  *pgxpool.Pool
	Cfg *config.Config
}

func NewGitHubRepositoryHandler(
	db *pgxpool.Pool,
	cfg *config.Config,
) *GitHubRepositoryHandler {
	return &GitHubRepositoryHandler{
		DB:  db,
		Cfg: cfg,
	}
}

func (h *GitHubRepositoryHandler) GetRepositories(c *gin.Context) {
	// Get the authenticated CloudDeploy user's ID from JWT middleware.
	userID := c.GetString("user_id")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Find this user's GitHub App installation.
	var installationID int64

	err := h.DB.QueryRow(
		c.Request.Context(),
		`SELECT installation_id
		 FROM github_installations
		 WHERE user_id = $1
		 ORDER BY created_at DESC
		 LIMIT 1`,
		userID,
	).Scan(&installationID)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "No GitHub installation found. Connect GitHub first.",
		})
		return
	}

	keyPath := h.Cfg.GitHubPrivateKeyPath

	if h.Cfg.GitHubAppID == "" {
		c.JSON(500, gin.H{
			"error": "GITHUB_APP_ID is missing",
		})
		return
	}

	if keyPath == "" {
		c.JSON(500, gin.H{
			"error": "GITHUB_PRIVATE_KEY_PATH is missing",
		})
		return
	}

	if _, err := os.Stat(keyPath); err != nil {
		c.JSON(500, gin.H{
			"error": "Private key file not found",
		})
		return
	}

	// Initialize the GitHub App client.
	client, err := githubclient.NewClient(
		h.Cfg.GitHubAppID,
		h.Cfg.GitHubPrivateKeyPath,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "GitHub App configuration error",
		})
		return
	}

	// Fetch repositories using this installation's access token.
	repositories, err := client.ListRepositories(
		c.Request.Context(),
		installationID,
	)

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": "Failed to fetch GitHub repositories",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"repositories": repositories,
		"count":        len(repositories),
	})
}
