package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"go.ngs.io/google-slides-go-mcp/auth"
)

// Config represents the application configuration
type Config struct {
	OAuth    auth.OAuthConfig `json:"oauth"`
	Services ServicesConfig   `json:"services"`
	Global   GlobalConfig     `json:"global"`
}

// ServicesConfig represents configuration for all services
type ServicesConfig struct {
	Accounts AccountsConfig `json:"accounts"`
	Slides   SlidesConfig   `json:"slides"`
}

// AccountsConfig represents Accounts service configuration
type AccountsConfig struct {
	Enabled bool `json:"enabled"`
}

// SlidesConfig represents Slides service configuration
type SlidesConfig struct {
	Enabled         bool `json:"enabled"`
	DefaultFontSize int  `json:"default_font_size,omitempty"`
	SlideWidth      int  `json:"slide_width,omitempty"`
	SlideHeight     int  `json:"slide_height,omitempty"`
}

// GlobalConfig represents global configuration
type GlobalConfig struct {
	LogLevel       string `json:"log_level,omitempty"`
	Timeout        int    `json:"timeout,omitempty"`
	RetryCount     int    `json:"retry_count,omitempty"`
	RetryDelay     int    `json:"retry_delay,omitempty"`
	MaxConcurrency int    `json:"max_concurrency,omitempty"`
}

// Load loads configuration from various sources
func Load() (*Config, error) {
	// Starting configuration load
	cfg := &Config{
		Services: ServicesConfig{
			Accounts: AccountsConfig{Enabled: true},
			Slides:   SlidesConfig{Enabled: true},
		},
		Global: GlobalConfig{
			LogLevel:       "info",
			Timeout:        300,
			RetryCount:     3,
			RetryDelay:     1000,
			MaxConcurrency: 10,
		},
	}

	// Try to load from config file
	configPaths := []string{
		"config.json",
		"config.local.json",
		filepath.Join(os.Getenv("HOME"), ".google-slides-go-mcp", "config.json"),
		"/etc/google-slides-go-mcp/config.json",
	}

	// Check config files
	for _, path := range configPaths {
		if err := cfg.loadFromFile(path); err == nil {
			break
		}
	}

	// Environment variables override file/default values.
	if err := cfg.loadFromEnv(); err != nil {
		return nil, fmt.Errorf("failed to load environment variables: %w", err)
	}

	// Validate configuration
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Set defaults
	cfg.setDefaults()

	return cfg, nil
}

// loadFromEnv loads configuration from environment variables
func (c *Config) loadFromEnv() error {
	// OAuth settings
	if clientID := os.Getenv("GOOGLE_CLIENT_ID"); clientID != "" {
		c.OAuth.ClientID = clientID
	}
	if clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET"); clientSecret != "" {
		c.OAuth.ClientSecret = clientSecret
	}
	if redirectURI := os.Getenv("GOOGLE_REDIRECT_URI"); redirectURI != "" {
		c.OAuth.RedirectURI = redirectURI
	}
	if tokenFile := os.Getenv("GOOGLE_TOKEN_FILE"); tokenFile != "" {
		c.OAuth.TokenFile = tokenFile
	}

	// Service enable/disable flags
	if os.Getenv("DISABLE_ACCOUNTS") == "true" {
		c.Services.Accounts.Enabled = false
	}
	if os.Getenv("DISABLE_SLIDES") == "true" {
		c.Services.Slides.Enabled = false
	}

	// Global settings
	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		c.Global.LogLevel = logLevel
	}

	return nil
}

// loadFromFile loads configuration from a JSON file
func (c *Config) loadFromFile(path string) error {
	// Clean the path to prevent directory traversal
	cleanPath := filepath.Clean(path)
	file, err := os.Open(cleanPath)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(c); err != nil {
		return fmt.Errorf("failed to decode config file %s: %w", path, err)
	}

	// Support config values like "${GOOGLE_CLIENT_ID}" in JSON files.
	c.OAuth.ClientID = os.ExpandEnv(c.OAuth.ClientID)
	c.OAuth.ClientSecret = os.ExpandEnv(c.OAuth.ClientSecret)
	c.OAuth.RedirectURI = os.ExpandEnv(c.OAuth.RedirectURI)
	c.OAuth.TokenFile = os.ExpandEnv(c.OAuth.TokenFile)

	return nil
}

// validate validates the configuration
func (c *Config) validate() error {
	// OAuth validation is done in the OAuth client
	// Just check if at least one service is enabled
	if !c.Services.Accounts.Enabled &&
		!c.Services.Slides.Enabled {
		return fmt.Errorf("at least one service must be enabled")
	}

	return nil
}

// setDefaults sets default values for configuration
func (c *Config) setDefaults() {
	// No runtime defaults are currently required for Accounts or Slides.
}

// SaveExample saves an example configuration file
func SaveExample(path string) error {
	// Clean the path to prevent directory traversal
	path = filepath.Clean(path)
	example := &Config{
		OAuth: auth.OAuthConfig{
			ClientID:     "${GOOGLE_CLIENT_ID}",
			ClientSecret: "${GOOGLE_CLIENT_SECRET}",
			RedirectURI:  "http://localhost:8080/callback",
			TokenFile:    "~/.google-slides-go-mcp-token.json",
			Scopes:       auth.DefaultScopes(),
		},
		Services: ServicesConfig{
			Accounts: AccountsConfig{
				Enabled: true,
			},
			Slides: SlidesConfig{
				Enabled:         true,
				DefaultFontSize: 14,
				SlideWidth:      720,
				SlideHeight:     405,
			},
		},
		Global: GlobalConfig{
			LogLevel:       "info",
			Timeout:        300,
			RetryCount:     3,
			RetryDelay:     1000,
			MaxConcurrency: 10,
		},
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(example)
}
