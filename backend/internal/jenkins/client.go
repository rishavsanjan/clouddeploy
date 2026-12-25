
package jenkins

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	BaseURL  string
	Username string
	APIToken string
	JobName  string
	HTTP     *http.Client
}

func NewClient(
	baseURL string,
	username string,
	apiToken string,
	jobName string,
) (*Client, error) {

	if baseURL == "" {
		return nil, errors.New("Jenkins URL is required")
	}

	if username == "" || apiToken == "" {
		return nil, errors.New("Jenkins credentials are required")
	}

	if jobName == "" {
		return nil, errors.New("Jenkins job name is required")
	}

	parsedURL, err := url.Parse(baseURL)
	if err != nil || parsedURL.Host == "" ||
		(parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		return nil, errors.New("invalid Jenkins URL")
	}

	return &Client{
		BaseURL:  strings.TrimRight(baseURL, "/"),
		Username: username,
		APIToken: apiToken,
		JobName:  jobName,
		HTTP: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// TriggerBuild starts a parameterized Jenkins build.
//
// It returns the URL of the Jenkins queue item.
// The build may not have started yet when this function returns.
func (j *Client) TriggerBuild(
	ctx context.Context,
	params map[string]string,
) (string, error) {

	endpoint := j.BaseURL +
		"/job/" + url.PathEscape(j.JobName) +
		"/buildWithParameters"

	form := url.Values{}

	for key, value := range params {
		form.Set(key, value)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		endpoint,
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return "", fmt.Errorf("could not create Jenkins request: %w", err)
	}

	req.SetBasicAuth(j.Username, j.APIToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := j.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("could not connect to Jenkins: %w", err)
	}
	defer resp.Body.Close()

	// Jenkins normally returns HTTP 201 when a build is queued.
	if resp.StatusCode != http.StatusCreated &&
		resp.StatusCode != http.StatusFound {
		return "", fmt.Errorf(
			"Jenkins rejected build request with status %d",
			resp.StatusCode,
		)
	}

	queueURL := resp.Header.Get("Location")
	if queueURL == "" {
		return "", errors.New("Jenkins did not return a queue URL")
	}

	// Convert a relative Location header into an absolute URL.
	if strings.HasPrefix(queueURL, "/") {
		queueURL = j.BaseURL + queueURL
	}

	parsedQueueURL, err := url.Parse(queueURL)
	if err != nil || parsedQueueURL.Host != mustHost(j.BaseURL) {
		return "", errors.New("Jenkins returned an invalid queue URL")
	}

	return queueURL, nil
}

func mustHost(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}

	return parsed.Host
}
