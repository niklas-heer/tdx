// Package config provides configuration management for tdx.
// This package handles recent files tracking and legacy YAML config support.
// Note: YAML config (config.yaml) is deprecated - use config.toml instead.
// Settings are now managed via cmd/tdx/userconfig.go.
package config

import (
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

// Config represents the global configuration for tdx
//
// Deprecated: Use config.toml instead. See cmd/tdx/userconfig.go for the new config structure.
type Config struct {
	FilterDone     *bool `yaml:"filter-done,omitempty"`      // Filter out completed tasks
	MaxVisible     *int  `yaml:"max-visible,omitempty"`      // Maximum visible tasks
	ShowHeadings   *bool `yaml:"show-headings,omitempty"`    // Show headings between tasks
	ReadOnly       *bool `yaml:"read-only,omitempty"`        // Open in read-only mode
	WordWrap       *bool `yaml:"word-wrap,omitempty"`        // Enable word wrapping
	MaxRecentFiles *int  `yaml:"max-recent-files,omitempty"` // Maximum number of recent files to track
}

// XDGConfigHome returns $XDG_CONFIG_HOME, or "" when it is unset or relative.
// The XDG Base Directory specification requires ignoring relative paths, which
// would otherwise scatter configuration and history across working directories.
func XDGConfigHome() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(dir) {
		return dir
	}
	return ""
}

// GetConfigDir returns the tdx config directory
// Follows XDG Base Directory specification on Unix-like systems
func GetConfigDir() (string, error) {
	var configDir string

	// Check XDG_CONFIG_HOME first
	if xdgConfig := XDGConfigHome(); xdgConfig != "" {
		configDir = xdgConfig
	} else {
		// Fall back to ~/.config
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configDir = filepath.Join(homeDir, ".config")
	}

	return filepath.Join(configDir, "tdx"), nil
}

// GetConfigPath returns the path to the config file
// Follows XDG Base Directory specification on Unix-like systems
func GetConfigPath() (string, error) {
	configDir, err := GetConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "config.yaml"), nil
}

// Load loads the global config file
// Returns an empty config if the file doesn't exist
func Load() (*Config, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return &Config{}, nil // Return empty config on error
	}

	// If config doesn't exist, return empty config (not an error)
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return &Config{}, nil
	}

	// Read config file
	data, err := os.ReadFile(configPath)
	if err != nil {
		return &Config{}, nil // Return empty config on error
	}

	// Parse YAML
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return &Config{}, err // Return error on parse failure
	}

	return &cfg, nil
}

// GetBool returns the value of a bool pointer or the default if nil
func (c *Config) GetBool(field string, defaultValue bool) bool {
	switch field {
	case "filter-done":
		if c.FilterDone != nil {
			return *c.FilterDone
		}
	case "show-headings":
		if c.ShowHeadings != nil {
			return *c.ShowHeadings
		}
	case "read-only":
		if c.ReadOnly != nil {
			return *c.ReadOnly
		}
	case "word-wrap":
		if c.WordWrap != nil {
			return *c.WordWrap
		}
	}
	return defaultValue
}

// GetInt returns the value of an int pointer or the default if nil
func (c *Config) GetInt(field string, defaultValue int) int {
	switch field {
	case "max-visible":
		if c.MaxVisible != nil {
			return *c.MaxVisible
		}
	case "max-recent-files":
		if c.MaxRecentFiles != nil {
			return *c.MaxRecentFiles
		}
	}
	return defaultValue
}
