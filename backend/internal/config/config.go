
package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort       string
	DatabaseURL   string
	JWTSecret     string

	GitHubAppID        string
	GitHubClientID     string
	GitHubClientSecret string
	GitHubAppSlug      string
	GitHubPrivateKeyPath string
	GitHubCallbackURL  string

	FrontendURL string

	JenkinsURL      string
JenkinsUsername string
JenkinsAPIToken string
JenkinsJobName  string
}

func LoadConfig() *Config {
	err := godotenv.Load()

	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		AppPort:       getEnv("APP_PORT", "5000"),
		DatabaseURL:   getEnv("DATABASE_URL", ""),
		JWTSecret:     getEnv("JWT_SECRET", ""),

		GitHubAppID:        getEnv("GITHUB_APP_ID", ""),
		GitHubClientID:     getEnv("GITHUB_CLIENT_ID", ""),
		GitHubClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
		GitHubAppSlug:      getEnv("GITHUB_APP_SLUG", ""),
		GitHubPrivateKeyPath: getEnv("GITHUB_PRIVATE_KEY_PATH", ""),
		GitHubCallbackURL:  getEnv("GITHUB_CALLBACK_URL", ""),

		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:3000"),
		JenkinsURL: getEnv("JENKINS_URL", ""),
		JenkinsUsername: getEnv("JENKINS_USERNAME", ""),
		JenkinsAPIToken: getEnv("JENKINS_API_TOKEN", ""),
		JenkinsJobName: getEnv("JENKINS_JOB_NAME", ""),

	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
