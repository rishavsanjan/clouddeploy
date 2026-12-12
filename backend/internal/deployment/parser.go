package deployment

import (
	"bytes"
	"fmt"
	"io"
	"path"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var serviceNameRegex = regexp.MustCompile(
	`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`,
)

// ParseConfig converts YAML content into an ApplicationConfig
// and validates the resulting configuration.
func ParseConfig(content []byte) (*ApplicationConfig, error) {
	if len(content) == 0 {
		return nil, fmt.Errorf("configuration file is empty")
	}

	// Prevent excessively large configuration files.
	if len(content) > 64*1024 {
		return nil, fmt.Errorf("configuration file exceeds 64 KB")
	}

	var cfg ApplicationConfig

	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true)

	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("invalid YAML configuration: %w", err)
	}

	// Only one YAML document is supported.
	var extra interface{}

	if err := decoder.Decode(&extra); err != io.EOF {
		if err != nil {
			return nil, fmt.Errorf("invalid additional YAML document: %w", err)
		}

		return nil, fmt.Errorf("multiple YAML documents are not supported")
	}

	if err := ValidateConfig(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// ValidateConfig validates application and service configuration.
func ValidateConfig(cfg *ApplicationConfig) error {
	if cfg == nil {
		return fmt.Errorf("configuration cannot be nil")
	}

	cfg.Name = strings.TrimSpace(cfg.Name)

	if cfg.Name == "" {
		return fmt.Errorf("application name is required")
	}

	if len(cfg.Name) > 100 {
		return fmt.Errorf("application name cannot exceed 100 characters")
	}

	if len(cfg.Services) == 0 {
		return fmt.Errorf("at least one service is required")
	}

	if len(cfg.Services) > 20 {
		return fmt.Errorf("maximum 20 services are allowed")
	}

	for name, service := range cfg.Services {
		if !serviceNameRegex.MatchString(name) || len(name) > 63 {
			return fmt.Errorf("invalid service name: %s", name)
		}

		if err := validateService(name, &service); err != nil {
			return err
		}

		cfg.Services[name] = service
	}

	return nil
}

func validateService(name string, service *ServiceConfig) error {
	service.Context = strings.TrimSpace(service.Context)
	service.Dockerfile = strings.TrimSpace(service.Dockerfile)

	if service.Context == "" {
		return fmt.Errorf("service %s: context is required", name)
	}

	if service.Dockerfile == "" {
		return fmt.Errorf("service %s: dockerfile is required", name)
	}

	if err := validateRelativePath(service.Context); err != nil {
		return fmt.Errorf("service %s: invalid context: %w", name, err)
	}

	if err := validateRelativePath(service.Dockerfile); err != nil {
		return fmt.Errorf("service %s: invalid dockerfile: %w", name, err)
	}

	if service.Port < 0 || service.Port > 65535 {
		return fmt.Errorf("service %s: port must be between 1 and 65535, or omitted", name)
	}

	if service.Port == 0 {
		// Port zero means this service does not expose a network port.
	}

	if service.Replicas == 0 {
		service.Replicas = 1
	}

	if service.Replicas < 1 || service.Replicas > 20 {
		return fmt.Errorf("service %s: replicas must be between 1 and 20", name)
	}

	return nil
}

// validateRelativePath prevents absolute paths and directory traversal.
func validateRelativePath(value string) error {
	if strings.Contains(value, "\\") {
		return fmt.Errorf("use forward slashes in paths")
	}

	if strings.HasPrefix(value, "/") {
		return fmt.Errorf("absolute paths are not allowed")
	}

	cleaned := path.Clean(value)

	if cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return fmt.Errorf("directory traversal is not allowed")
	}

	return nil
}
