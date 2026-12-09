package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"clouddeploy/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type GitHubHandler struct {
	DB  *pgxpool.Pool
	Cfg *config.Config
}

func NewGitHubHandler(db *pgxpool.Pool, cfg *config.Config) *GitHubHandler {
	return &GitHubHandler{
		DB:  db,
		Cfg: cfg,
	}
}

// StartInstallation creates a secure state and returns the GitHub installation URL.
func (h *GitHubHandler) StartInstallation(c *gin.Context) {
	userID := c.GetString("user_id")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if h.Cfg.GitHubAppSlug == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "GitHub App slug is not configured"})
		return
	}

	randomBytes := make([]byte, 32)

	if _, err := rand.Read(randomBytes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate state"})
		return
	}

	state := base64.RawURLEncoding.EncodeToString(randomBytes)

	hash := sha256.Sum256([]byte(state))
	stateHash := hex.EncodeToString(hash[:])

	expiresAt := time.Now().UTC().Add(10 * time.Minute)

	_, err := h.DB.Exec(
		c.Request.Context(),
		`INSERT INTO github_installation_states
		 (state_hash, user_id, expires_at)
		 VALUES ($1, $2, $3)`,
		stateHash,
		userID,
		expiresAt,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create installation session"})
		return
	}

	installURL := url.URL{
		Scheme: "https",
		Host:   "github.com",
		Path:   "/apps/" + h.Cfg.GitHubAppSlug + "/installations/new",
	}

	query := installURL.Query()
	query.Set("state", state)
	installURL.RawQuery = query.Encode()

	c.JSON(http.StatusOK, gin.H{"url": installURL.String()})
}

// Callback handles GitHub's redirect after installation and user authorization.
func (h *GitHubHandler) Callback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")
	installationID := c.Query("installation_id")

	if code == "" || state == "" || installationID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing GitHub callback parameters"})
		return
	}

	id, err := strconv.ParseInt(installationID, 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid installation ID"})
		return
	}

	if h.Cfg.GitHubClientID == "" ||
		h.Cfg.GitHubClientSecret == "" ||
		h.Cfg.GitHubCallbackURL == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "GitHub OAuth configuration is incomplete"})
		return
	}

	// Hash the returned state. Only its hash is stored in our database.
	hash := sha256.Sum256([]byte(state))
	stateHash := hex.EncodeToString(hash[:])

	var exists bool

	err = h.DB.QueryRow(
		c.Request.Context(),
		`SELECT EXISTS (
			SELECT 1
			FROM github_installation_states
			WHERE state_hash = $1 AND expires_at > NOW()
		)`,
		stateHash,
	).Scan(&exists)

	if err != nil || !exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expired installation state"})
		return
	}

	// Exchange the temporary authorization code for a GitHub user token.
	userToken, err := h.exchangeCode(c, code)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "GitHub authorization failed"})
		return
	}

	// Verify that this token represents a valid GitHub user.
	if err := h.verifyGitHubUser(c, userToken); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Could not verify GitHub user"})
		return
	}

	// Confirm that this user can access the installation returned by GitHub.
	accountLogin, accountType, err := h.findUserInstallation(c, userToken, id)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Installation could not be verified for this GitHub user"})
		return
	}

	// Consume the state and save the installation atomically.
	tx, err := h.DB.Begin(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database transaction failed"})
		return
	}
	defer tx.Rollback(c.Request.Context())

	var userID string

	err = tx.QueryRow(
		c.Request.Context(),
		`DELETE FROM github_installation_states
		 WHERE state_hash = $1 AND expires_at > NOW()
		 RETURNING user_id`,
		stateHash,
	).Scan(&userID)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Installation state expired or already used"})
		return
	}

	result, err := tx.Exec(
		c.Request.Context(),
		`INSERT INTO github_installations
		 (user_id, installation_id, account_login, account_type)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (installation_id)
		 DO UPDATE SET
		    account_login = EXCLUDED.account_login,
		    account_type = EXCLUDED.account_type
		 WHERE github_installations.user_id = EXCLUDED.user_id`,
		userID,
		id,
		accountLogin,
		accountType,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save GitHub installation"})
		return
	}

	if result.RowsAffected() == 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "This GitHub installation is already connected to another CloudDeploy user"})
		return
	}

	if err := tx.Commit(c.Request.Context()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to complete GitHub connection"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "GitHub connected successfully",
		"account":      accountLogin,
		"account_type": accountType,
	})
}

// exchangeCode exchanges GitHub's temporary OAuth code for a user access token.
func (h *GitHubHandler) exchangeCode(c *gin.Context, code string) (string, error) {
	params := url.Values{}
	params.Set("client_id", h.Cfg.GitHubClientID)
	params.Set("client_secret", h.Cfg.GitHubClientSecret)
	params.Set("code", code)
	params.Set("redirect_uri", h.Cfg.GitHubCallbackURL)

	endpoint := "https://github.com/login/oauth/access_token?" + params.Encode()

	req, err := http.NewRequestWithContext(
		c.Request.Context(),
		http.MethodPost,
		endpoint,
		nil,
	)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub token exchange returned status %d", resp.StatusCode)
	}

	var tokenResponse struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
		return "", err
	}

	if tokenResponse.AccessToken == "" {
		return "", fmt.Errorf("GitHub did not return an access token")
	}

	return tokenResponse.AccessToken, nil
}

// verifyGitHubUser checks that the user token is valid.
func (h *GitHubHandler) verifyGitHubUser(c *gin.Context, token string) error {
	req, err := http.NewRequestWithContext(
		c.Request.Context(),
		http.MethodGet,
		"https://api.github.com/user",
		nil,
	)
	if err != nil {
		return err
	}

	setGitHubHeaders(req, token)

	client := &http.Client{Timeout: 15 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub user verification returned status %d", resp.StatusCode)
	}

	return nil
}

// findUserInstallation checks whether the GitHub user can access this installation.
func (h *GitHubHandler) findUserInstallation(
	c *gin.Context,
	token string,
	installationID int64,
) (string, string, error) {
	client := &http.Client{Timeout: 15 * time.Second}

	// Check multiple pages in case the user has many installations.
	for page := 1; page <= 10; page++ {
		endpoint := fmt.Sprintf(
			"https://api.github.com/user/installations?per_page=100&page=%d",
			page,
		)

		req, err := http.NewRequestWithContext(
			c.Request.Context(),
			http.MethodGet,
			endpoint,
			nil,
		)
		if err != nil {
			return "", "", err
		}

		setGitHubHeaders(req, token)

		resp, err := client.Do(req)
		if err != nil {
			return "", "", err
		}

		var result struct {
			TotalCount    int `json:"total_count"`
			Installations []struct {
				ID      int64 `json:"id"`
				Account struct {
					Login string `json:"login"`
					Type  string `json:"type"`
				} `json:"account"`
			} `json:"installations"`
		}

		decodeErr := json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()

		if decodeErr != nil {
			return "", "", decodeErr
		}

		if resp.StatusCode != http.StatusOK {
			return "", "", fmt.Errorf("GitHub installation lookup returned status %d", resp.StatusCode)
		}

		for _, installation := range result.Installations {
			if installation.ID == installationID {
				return installation.Account.Login, installation.Account.Type, nil
			}
		}

		if len(result.Installations) < 100 {
			break
		}
	}

	return "", "", fmt.Errorf("installation not found for this user")
}

func setGitHubHeaders(req *http.Request, token string) {
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
}
