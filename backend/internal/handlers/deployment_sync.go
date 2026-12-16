package handlers

import (
	"context"
	"net/http"
	"path"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"clouddeploy/internal/deployment"
	githubclient "clouddeploy/internal/github"
	"clouddeploy/internal/models"
)

// SyncConfig fetches, validates and saves application services.
func (h *DeploymentConfigHandler) SyncConfig(c *gin.Context) {
	ctx := c.Request.Context()

	userID := c.GetString("user_id")
	appID := c.Param("id")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "user ID missing from authentication context",
		})
		return
	}

	if appID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "application ID is required",
		})
		return
	}

	// 1. Get application belonging to this user.
	var repositoryURL string
	var branch string

	err := h.DB.QueryRow(ctx, `
        SELECT repository_url, branch
        FROM applications
        WHERE id = $1 AND user_id = $2
    `, appID, userID).Scan(&repositoryURL, &branch)

	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "application not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":  "could not fetch application",
			"reason": err.Error(),
		})
		return
	}

	// 2. Parse GitHub repository URL.
	owner, repo, err := parseGitHubRepositoryURL(repositoryURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid GitHub repository URL",
		})
		return
	}

	// 3. Get user's GitHub installation.
	var installationID int64

	err = h.DB.QueryRow(ctx, `
        SELECT installation_id
        FROM github_installations
        WHERE user_id = $1
    `, userID).Scan(&installationID)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "GitHub App is not connected",
		})
		return
	}

	// 4. Create GitHub client.
	client, err := githubclient.NewClient(
		h.Cfg.GitHubAppID,
		h.Cfg.GitHubPrivateKeyPath,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not initialize GitHub client",
		})
		return
	}

	// 5. Fetch clouddeploy.yaml.
	content, err := client.GetConfigFile(
		ctx,
		installationID,
		owner,
		repo,
		branch,
	)

	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": "could not fetch clouddeploy.yaml: " + err.Error(),
		})
		return
	}

	// 6. Parse YAML.
	cfg, err := deployment.ParseConfig(content)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 7. Verify repository paths.
	var checks []githubclient.PathCheck

	for serviceName, service := range cfg.Services {
		checks = append(checks,
			githubclient.PathCheck{
				Path:         service.Context,
				ExpectedType: "dir",
				Label:        serviceName + " build context",
			},
			githubclient.PathCheck{
				Path:         path.Join(service.Context, service.Dockerfile),
				ExpectedType: "file",
				Label:        serviceName + " Dockerfile",
			},
		)
	}

	err = client.VerifyPaths(
		ctx,
		installationID,
		owner,
		repo,
		branch,
		checks,
	)

	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": err.Error(),
		})
		return
	}

	// 8. Start database transaction.
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not start database transaction",
		})
		return
	}

	defer tx.Rollback(ctx)

	// 9. Remove previous service configurations.
	_, err = tx.Exec(ctx, `
        DELETE FROM services
        WHERE application_id = $1
    `, appID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not replace existing services",
		})
		return
	}

	// 10. Insert updated services.
	for name, service := range cfg.Services {
		var port *int

		if service.Port > 0 {
			port = &service.Port
		}

		_, err = tx.Exec(ctx, `
            INSERT INTO services (
                application_id,
                name,
                context_path,
                dockerfile_path,
                port,
                replicas
            )
            VALUES ($1, $2, $3, $4, $5, $6)
        `,
			appID,
			name,
			service.Context,
			service.Dockerfile,
			port,
			service.Replicas,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "could not save service: " + name,
			})
			return
		}
	}

	// 11. Commit transaction.
	if err := tx.Commit(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "could not commit services",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "services synchronized successfully",
		"application":   cfg.Name,
		"service_count": len(cfg.Services),
	})
}

// Keep this import used by the handler's context-aware DB operations
// if you later extract transaction logic into a helper.
var _ context.Context
var _ = models.Service{}
