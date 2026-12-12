package github

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"encoding/base64"
	"github.com/golang-jwt/jwt/v5"
	"net/url"
	"strings"
)

const (
	githubAPI        = "https://api.github.com"
	githubAPIVersion = "2026-03-10"
)

type Client struct {
	AppID      string
	PrivateKey *rsa.PrivateKey
	HTTPClient *http.Client
}

func NewClient(appID, privateKeyPath string) (*Client, error) {
	if appID == "" || privateKeyPath == "" {
		return nil, fmt.Errorf("GitHub App ID or private key path is missing")
	}

	keyBytes, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read GitHub private key: %w", err)
	}

	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse GitHub private key: %w", err)
	}

	return &Client{
		AppID:      appID,
		PrivateKey: privateKey,
		HTTPClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}, nil
}

// GenerateAppJWT creates a short-lived JWT to authenticate as the GitHub App.
func (g *Client) GenerateAppJWT() (string, error) {
	now := time.Now()

	claims := jwt.MapClaims{
		"iat": now.Add(-60 * time.Second).Unix(),
		"exp": now.Add(9 * time.Minute).Unix(),
		"iss": g.AppID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	return token.SignedString(g.PrivateKey)
}

type installationTokenResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// GenerateInstallationToken exchanges the App JWT for an installation token.
func (g *Client) GenerateInstallationToken(
	ctx context.Context,
	installationID int64,
) (string, error) {
	appJWT, err := g.GenerateAppJWT()
	if err != nil {
		return "", err
	}

	endpoint := fmt.Sprintf(
		"%s/app/installations/%d/access_tokens",
		githubAPI,
		installationID,
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		bytes.NewBufferString("{}"),
	)
	if err != nil {
		return "", err
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+appJWT)
	req.Header.Set("X-GitHub-Api-Version", githubAPIVersion)
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf(
			"GitHub installation token request failed with status %d",
			resp.StatusCode,
		)
	}

	var result installationTokenResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.Token == "" {
		return "", fmt.Errorf("GitHub returned an empty installation token")
	}

	return result.Token, nil
}

type Repository struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	FullName      string `json:"full_name"`
	Private       bool   `json:"private"`
	HTMLURL       string `json:"html_url"`
	DefaultBranch string `json:"default_branch"`
}

type repositoriesResponse struct {
	TotalCount   int          `json:"total_count"`
	Repositories []Repository `json:"repositories"`
}

// ListRepositories fetches repositories accessible to an installation.
func (g *Client) ListRepositories(
	ctx context.Context,
	installationID int64,
) ([]Repository, error) {
	installationToken, err := g.GenerateInstallationToken(
		ctx,
		installationID,
	)
	if err != nil {
		return nil, err
	}

	var repositories []Repository

	for page := 1; ; page++ {
		endpoint := fmt.Sprintf(
			"%s/installation/repositories?per_page=100&page=%s",
			githubAPI,
			strconv.Itoa(page),
		)

		req, err := http.NewRequestWithContext(
			ctx,
			http.MethodGet,
			endpoint,
			nil,
		)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("Authorization", "Bearer "+installationToken)
		req.Header.Set("X-GitHub-Api-Version", githubAPIVersion)

		resp, err := g.HTTPClient.Do(req)
		if err != nil {
			return nil, err
		}

		var result repositoriesResponse
		decodeErr := json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()

		if decodeErr != nil {
			return nil, decodeErr
		}

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf(
				"GitHub repository request failed with status %d",
				resp.StatusCode,
			)
		}

		repositories = append(repositories, result.Repositories...)

		if len(result.Repositories) < 100 {
			break
		}
	}

	return repositories, nil
}

type Branch struct {
	Name string `json:"name"`
}

// ListBranches retrieves branches available to a GitHub installation.
func (g *Client) ListBranches(
	ctx context.Context,
	installationID int64,
	owner string,
	repo string,
) ([]Branch, error) {
	if owner == "" || repo == "" {
		return nil, fmt.Errorf("repository owner and name are required")
	}

	installationToken, err := g.GenerateInstallationToken(ctx, installationID)
	if err != nil {
		return nil, err
	}

	var branches []Branch

	for page := 1; ; page++ {
		endpoint := fmt.Sprintf(
			"%s/repos/%s/%s/branches?per_page=100&page=%d",
			githubAPI,
			url.PathEscape(owner),
			url.PathEscape(repo),
			page,
		)

		req, err := http.NewRequestWithContext(
			ctx,
			http.MethodGet,
			endpoint,
			nil,
		)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("Authorization", "Bearer "+installationToken)
		req.Header.Set("X-GitHub-Api-Version", githubAPIVersion)

		resp, err := g.HTTPClient.Do(req)
		if err != nil {
			return nil, err
		}

		var pageBranches []Branch
		decodeErr := json.NewDecoder(resp.Body).Decode(&pageBranches)
		resp.Body.Close()

		if decodeErr != nil {
			return nil, decodeErr
		}

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf(
				"GitHub branch request failed with status %d",
				resp.StatusCode,
			)
		}

		branches = append(branches, pageBranches...)

		if len(pageBranches) < 100 {
			break
		}
	}

	return branches, nil
}

// GetConfigFile retrieves a file from a repository using an installation token.
func (g *Client) GetConfigFile(
	ctx context.Context,
	installationID int64,
	owner string,
	repo string,
	branch string,
) ([]byte, error) {
	if owner == "" || repo == "" || branch == "" {
		return nil, fmt.Errorf("owner, repository and branch are required")
	}

	// Generate an installation access token.
	installationToken, err := g.GenerateInstallationToken(
		ctx,
		installationID,
	)
	if err != nil {
		return nil, err
	}

	// Request clouddeploy.yaml from the selected branch.
	endpoint := fmt.Sprintf(
		"%s/repos/%s/%s/contents/clouddeploy.yaml?ref=%s",
		githubAPI,
		url.PathEscape(owner),
		url.PathEscape(repo),
		url.QueryEscape(branch),
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+installationToken)
	req.Header.Set("X-GitHub-Api-Version", githubAPIVersion)

	resp, err := g.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"GitHub config file request failed with status %d",
			resp.StatusCode,
		)
	}

	var file struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		Encoding string `json:"encoding"`
		Content  string `json:"content"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&file); err != nil {
		return nil, fmt.Errorf("failed to decode GitHub response: %w", err)
	}

	if file.Type != "file" {
		return nil, fmt.Errorf("clouddeploy.yaml is not a file")
	}

	if file.Encoding != "base64" {
		return nil, fmt.Errorf("unsupported GitHub file encoding: %s", file.Encoding)
	}

	// GitHub returns Base64 content, sometimes with line breaks.
	cleanContent := strings.Join(strings.Fields(file.Content), "")

	content, err := base64.StdEncoding.DecodeString(cleanContent)
	if err != nil {
		return nil, fmt.Errorf("failed to decode configuration file: %w", err)
	}

	return content, nil
}
