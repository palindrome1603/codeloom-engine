package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config represents the OpenCode configuration
type Config struct {
	DefaultAgent   string                 `json:"default_agent"`
	DefaultModel   string                 `json:"default_model"`
	DefaultProvider string                `json:"default_provider"`
	Providers      map[string]Provider    `json:"providers"`
	Permissions    map[string]any         `json:"permissions"`
	Agents         map[string]AgentConfig `json:"agents"`
}

// Provider represents provider configuration
type Provider struct {
	APIKey string `json:"api_key"`
	OrgID  string `json:"org_id"`
}

// AgentConfig represents custom agent configuration
type AgentConfig struct {
	Description string         `json:"description"`
	Mode        string         `json:"mode"`
	Permissions map[string]any `json:"permissions"`
	Temperature *float64       `json:"temperature"`
	Model       string         `json:"model"`
}

// Service manages configuration
type Service interface {
	// Load loads configuration from file
	Load() (*Config, error)

	// Save saves configuration to file
	Save(config *Config) error

	// GetAPIKey gets API key for a provider
	GetAPIKey(provider string) (string, error)
}

// service implements Service
type service struct {
	configPath string
	config     *Config
}

// New creates a new config service
func New(configPath string) Service {
	return &service{
		configPath: configPath,
	}
}

// Load loads configuration
func (s *service) Load() (*Config, error) {
	// Try to read config file
	data, err := os.ReadFile(s.configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return default config
			return s.defaultConfig(), nil
		}
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	// Parse JSON
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	s.config = &config
	return &config, nil
}

// Save saves configuration
func (s *service) Save(config *Config) error {
	// Marshal to JSON
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Ensure directory exists
	dir := filepath.Dir(s.configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Write file
	if err := os.WriteFile(s.configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	s.config = config
	return nil
}

// GetAPIKey gets API key for a provider
func (s *service) GetAPIKey(provider string) (string, error) {
	// Check environment variable first
	envKey := os.Getenv(envVarForProvider(provider))
	if envKey != "" {
		return envKey, nil
	}

	// Check config
	if s.config != nil {
		if prov, ok := s.config.Providers[provider]; ok {
			if prov.APIKey != "" {
				return prov.APIKey, nil
			}
		}
	}

	return "", fmt.Errorf("API key not found for provider %s", provider)
}

// defaultConfig returns default configuration
func (s *service) defaultConfig() *Config {
	return &Config{
		DefaultAgent:    "build",
		DefaultModel:    "gpt-5.4",
		DefaultProvider: "openai",
		Providers:       make(map[string]Provider),
		Permissions:     make(map[string]any),
		Agents:          make(map[string]AgentConfig),
	}
}

// envVarForProvider returns the environment variable name for a provider
func envVarForProvider(provider string) string {
	switch provider {
	case "openai":
		return "OPENAI_API_KEY"
	case "anthropic":
		return "ANTHROPIC_API_KEY"
	case "google":
		return "GOOGLE_API_KEY"
	default:
		return ""
	}
}
