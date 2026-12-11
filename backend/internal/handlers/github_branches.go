package handlers

import (
	"net/http"

	"clouddeploy/internal/config"
	githubclient "clouddeploy/internal/github"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type GitHubBranchHandler struct {
	DB  *pgxpool.Pool
	Cfg *config.Config
}

func NewGitHubBranchHandler(
	db *pgxpool.Pool,
	cfg *config.Config,
) *GitHubBranchHandler {
	return &GitHubBranchHandler{
		DB:  db,
		Cfg: cfg,
	}
}

func (h *GitHubBranchHandler) GetBranches(c *gin.Context) {
	userID := c.GetString("user_id")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	owner := c.Param("owner")
	repo := c.Param("repo")

	if owner == "" || repo == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Repository owner and name are required",
		})
		return
	}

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
			"error": "No GitHub installation found",
		})
		return
	}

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

	branches, err := client.ListBranches(
		c.Request.Context(),
		installationID,
		owner,
		repo,
	)

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": "Failed to fetch repository branches",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"branches": branches,
		"count":    len(branches),
	})
}
