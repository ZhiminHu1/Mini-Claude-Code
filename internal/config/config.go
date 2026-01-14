package config

import (
	"fmt"
	"os"
	"strings"
)

const (
	// Default configuration values
	DefaultBaseURL   = "https://open.bigmodel.cn/api/paas/v4"
	DefaultModel     = "glm-4.7"
	DefaultMaxTokens = 65536
)

// Config holds the application configuration
type Config struct {
	APIKey    string
	BaseURL   string
	Model     string
	WorkDir   string
	MaxTokens int
	Debug     bool
	Stream    bool
	Thinking  bool
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	workDir, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("get working directory: %w", err)
	}

	apiKey := strings.TrimSpace(os.Getenv("API_KEY"))
	if apiKey == "" {
		return nil, fmt.Errorf("API_KEY is required")
	}

	baseURL := strings.TrimSpace(os.Getenv("BASE_URL"))
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	model := strings.TrimSpace(os.Getenv("MODEL"))
	if model == "" {
		model = DefaultModel
	}

	cfg := &Config{
		APIKey:   apiKey,
		BaseURL:  baseURL,
		Model:    model,
		WorkDir:  workDir,
		Debug:    os.Getenv("DEBUG") == "true",
		Stream:   os.Getenv("STREAM") == "true",
		Thinking: os.Getenv("THINKING") == "true",
	}

	// Parse max_tokens if provided
	if maxTokensStr := strings.TrimSpace(os.Getenv("MAX_TOKENS")); maxTokensStr != "" {
		var maxTokens int
		if _, err := fmt.Sscanf(maxTokensStr, "%d", &maxTokens); err == nil && maxTokens > 0 {
			cfg.MaxTokens = maxTokens
		} else {
			cfg.MaxTokens = DefaultMaxTokens
		}
	} else {
		cfg.MaxTokens = DefaultMaxTokens
	}

	return cfg, nil
}

// APIEndpoint returns the full API endpoint URL
func (c *Config) APIEndpoint() string {
	return c.BaseURL + "/chat/completions"
}
