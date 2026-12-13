package handlers

import (
	"net/http"
	"net/url"
	"strings"

	"clouddeploy/internal/config"
	"clouddeploy/internal/deployment"
	githubclient "clouddeploy/internal/github"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"path"
)

var errInvalidGitHubURL = fmt.Errorf("invalid GitHub repository URL")

type DeploymentConfigHandler struct {
	DB  *pgxpool.Pool
	Cfg *config.Config
}

func NewDeploymentConfigHandler(
	db *pgxpool.Pool,
	cfg *config.Config,
) *DeploymentConfigHandler {
	return &DeploymentConfigHandler{
		DB:  db,
		Cfg: cfg,
	}
}

func (h *DeploymentConfigHandler) ValidateConfig(c *gin.Context) {
	userID := c.GetString("user_id")
	appID := c.Param("id")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Retrieve the application only if it belongs to this user.
	var repositoryURL string
	var branch string

	err := h.DB.QueryRow(
		c.Request.Context(),
		`SELECT repository_url, branch
		 FROM applications
		 WHERE id = $1 AND user_id = $2`,
		appID,
		userID,
	).Scan(&repositoryURL, &branch)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Application not found",
		})
		return
	}

	// Extract GitHub owner and repository from the saved URL.
	owner, repo, err := parseGitHubRepositoryURL(repositoryURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid GitHub repository URL",
		})
		return
	}

	// Retrieve the installation belonging to this CloudDeploy user.
	var installationID int64

	err = h.DB.QueryRow(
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

	// Initialize GitHub App client.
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

	// Fetch clouddeploy.yaml from the selected repository and branch.
	content, err := client.GetConfigFile(
		c.Request.Context(),
		installationID,
		owner,
		repo,
		branch,
	)

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": "Could not retrieve clouddeploy.yaml from GitHub",
		})
		return
	}

	// Parse and validate YAML.
	cfg, err := deployment.ParseConfig(content)

	// Verify build contexts and Dockerfiles against GitHub.
	var checks []githubclient.PathCheck

	for serviceName, service := range cfg.Services {
		contextPath := service.Context

		// Verify that the build context exists as a directory.
		checks = append(checks, githubclient.PathCheck{
			Path:         contextPath,
			ExpectedType: "dir",
			Label:        serviceName + " build context",
		})

		// Dockerfile path is relative to the build context.
		dockerfilePath := path.Join(contextPath, service.Dockerfile)

		checks = append(checks, githubclient.PathCheck{
			Path:         dockerfilePath,
			ExpectedType: "file",
			Label:        serviceName + " Dockerfile",
		})
	}

	if err := client.VerifyPaths(
		c.Request.Context(),
		installationID,
		owner,
		repo,
		branch,
		checks,
	); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"valid": false,
			"error": err.Error(),
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"valid": false,
			"error": err.Error(),
		})
		return
	}

	// Convert services into a response-friendly structure.
	services := make(map[string]deployment.ServiceConfig)

	for name, service := range cfg.Services {
		services[name] = service
	}

	c.JSON(http.StatusOK, gin.H{
		"valid": true,
		"application": gin.H{
			"name": cfg.Name,
		},
		"repository": repositoryURL,
		"branch":     branch,
		"services":   services,
		"count":      len(services),
	})
}

// parseGitHubRepositoryURL extracts owner and repository from a GitHub URL.
func parseGitHubRepositoryURL(rawURL string) (string, string, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", "", err
	}

	if parsedURL.Scheme != "https" ||
		!strings.EqualFold(parsedURL.Hostname(), "github.com") ||
		parsedURL.User != nil {
		return "", "", errInvalidGitHubURL
	}

	parts := strings.Split(strings.Trim(parsedURL.Path, "/"), "/")

	if len(parts) != 2 {
		return "", "", errInvalidGitHubURL
	}

	owner := parts[0]
	repo := strings.TrimSuffix(parts[1], ".git")

	if owner == "" || repo == "" {
		return "", "", errInvalidGitHubURL
	}

	return owner, repo, nil
}
