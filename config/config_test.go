package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigDefaults(t *testing.T) {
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

	cfg.setDefaults()
}

func TestConfigValidation(t *testing.T) {
	// Test with no services enabled
	cfg := &Config{
		Services: ServicesConfig{
			Accounts: AccountsConfig{Enabled: false},
			Slides:   SlidesConfig{Enabled: false},
		},
	}

	err := cfg.validate()
	if err == nil {
		t.Error("Expected validation error when no services are enabled")
	}

	// Test with at least one service enabled
	cfg.Services.Slides.Enabled = true
	err = cfg.validate()
	if err != nil {
		t.Errorf("Expected no validation error with Slides enabled, got: %v", err)
	}
}

func TestSaveExample(t *testing.T) {
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test-example.json")

	err := SaveExample(testFile)
	if err != nil {
		t.Fatalf("Failed to save example config: %v", err)
	}

	// Check if file exists
	if _, err := os.Stat(testFile); os.IsNotExist(err) {
		t.Error("Example config file was not created")
	}

	// Clean up
	_ = os.Remove(testFile)
}
