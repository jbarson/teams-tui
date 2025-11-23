package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config holds application configuration
type Config struct {
	ClientID     string `json:"client_id"`
	TenantID     string `json:"tenant_id"`
	TokenPath    string `json:"token_path"`
	ConfigPath   string `json:"config_path"`
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()
	tokenPath := filepath.Join(homeDir, ".config", "teams-tui", "token.json")
	configPath := filepath.Join(homeDir, ".config", "teams-tui", "config.json")
	
	return &Config{
		ClientID:   "", // Will be set by user
		TenantID:   "common", // Default to common tenant
		TokenPath:  tokenPath,
		ConfigPath: configPath,
	}
}

// LoadConfig loads configuration from file or returns default
func LoadConfig() (*Config, error) {
	homeDir, _ := os.UserHomeDir()
	configPath := filepath.Join(homeDir, ".config", "teams-tui", "config.json")
	
	cfg := DefaultConfig()
	cfg.ConfigPath = configPath
	
	// Check for environment variable first
	if clientID := os.Getenv("TEAMS_TUI_CLIENT_ID"); clientID != "" {
		cfg.ClientID = clientID
	}
	
	// Try to load from file
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return default config if file doesn't exist
			return cfg, nil
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}
	
	// Environment variable overrides file config
	if clientID := os.Getenv("TEAMS_TUI_CLIENT_ID"); clientID != "" {
		cfg.ClientID = clientID
	}
	
	// Ensure paths are set
	if cfg.TokenPath == "" {
		cfg.TokenPath = filepath.Join(homeDir, ".config", "teams-tui", "token.json")
	}
	
	return cfg, nil
}

// SaveConfig saves configuration to file
func (c *Config) SaveConfig() error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(c.ConfigPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	
	if err := os.WriteFile(c.ConfigPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}
	
	return nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.ClientID == "" {
		return fmt.Errorf("client_id is required")
	}
	return nil
}

